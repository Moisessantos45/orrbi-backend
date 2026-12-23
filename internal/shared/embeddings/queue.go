package embeddings

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const (
	StreamKey           = "stream:embeddings"
	DeadLetterStreamKey = "stream:embeddings:dlq"
	ConsumerGroup       = "cg:embeddings"

	EntityTypeCandidate = "candidate"
	EntityTypeJobOffer  = "job_offer"

	MaxRetries       = 5
	streamReadBlock  = 2 * time.Second
	claimMinIdleTime = 30 * time.Second
)

type Queue struct {
	rd *redis.Client
}

func NewQueue(rd *redis.Client) *Queue {
	return &Queue{rd: rd}
}

func (q *Queue) enqueue(ctx context.Context, entityType string, entityID uint64, attempt int) error {
	if q == nil || q.rd == nil {
		return errors.New("redis client no inicializado para cola de embeddings")
	}
	if entityID == 0 {
		return errors.New("entityID inválido")
	}

	return q.rd.XAdd(ctx, &redis.XAddArgs{
		Stream: StreamKey,
		Values: map[string]any{
			"entity_type": entityType,
			"entity_id":   strconv.FormatUint(entityID, 10),
			"attempt":     strconv.Itoa(attempt),
			"enqueued_at": time.Now().UTC().Format(time.RFC3339),
		},
	}).Err()
}

func (q *Queue) EnqueueCandidateEmbedding(ctx context.Context, authID uint64) error {
	return q.enqueue(ctx, EntityTypeCandidate, authID, 1)
}

func (q *Queue) EnqueueJobOfferEmbedding(ctx context.Context, jobOfferID uint64) error {
	return q.enqueue(ctx, EntityTypeJobOffer, jobOfferID, 1)
}

type WorkerPool struct {
	rd      *redis.Client
	repo    *Repository
	client  *Client
	queue   *Queue
	workers int
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

var (
	DefaultQueue      *Queue
	DefaultWorkerPool *WorkerPool
)

func Init(ctx context.Context, rd *redis.Client, db *gorm.DB, workers int) error {
	if rd == nil || db == nil {
		return errors.New("redis y gorm DB son requeridos para inicializar embeddings")
	}
	if workers <= 0 {
		workers = 2
	}

	DefaultQueue = NewQueue(rd)
	DefaultWorkerPool = &WorkerPool{
		rd:      rd,
		repo:    NewRepository(db),
		client:  NewClient(),
		queue:   DefaultQueue,
		workers: workers,
	}

	return DefaultWorkerPool.Start(ctx)
}

func Shutdown(timeout time.Duration) {
	if DefaultWorkerPool != nil {
		DefaultWorkerPool.Shutdown(timeout)
	}
}

func (wp *WorkerPool) ensureConsumerGroup(ctx context.Context) error {
	err := wp.rd.XGroupCreateMkStream(ctx, StreamKey, ConsumerGroup, "0").Err()
	if err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
		return err
	}
	return nil
}

func (wp *WorkerPool) Start(parentCtx context.Context) error {
	if err := wp.ensureConsumerGroup(parentCtx); err != nil {
		return fmt.Errorf("error creando consumer group de embeddings: %w", err)
	}

	ctx, cancel := context.WithCancel(parentCtx)
	wp.cancel = cancel

	for i := range wp.workers {
		consumerName := fmt.Sprintf("worker-%d", i+1)
		wp.wg.Add(1)
		go wp.runWorker(ctx, consumerName)
	}

	return nil
}

func (wp *WorkerPool) Shutdown(timeout time.Duration) {
	if wp.cancel != nil {
		wp.cancel()
	}

	done := make(chan struct{})
	go func() {
		wp.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		log.Println("Embeddings worker pool shutdown completado")
	case <-time.After(timeout):
		log.Println("Embeddings worker pool shutdown timeout")
	}
}

func (wp *WorkerPool) runWorker(ctx context.Context, consumerName string) {
	defer wp.wg.Done()

	wp.reclaimPending(ctx, consumerName)

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		streams, err := wp.rd.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    ConsumerGroup,
			Consumer: consumerName,
			Streams:  []string{StreamKey, ">"},
			Count:    5,
			Block:    streamReadBlock,
		}).Result()

		if err != nil {
			if errors.Is(err, redis.Nil) || errors.Is(err, context.Canceled) {
				continue
			}
			log.Printf("embeddings %s error leyendo stream: %v", consumerName, err)
			time.Sleep(time.Second)
			continue
		}

		for _, stream := range streams {
			for _, msg := range stream.Messages {
				wp.handleMessage(ctx, consumerName, msg)
			}
		}
	}
}

func (wp *WorkerPool) reclaimPending(ctx context.Context, consumerName string) {
	start := "0-0"
	for {
		msgs, nextStart, err := wp.rd.XAutoClaim(ctx, &redis.XAutoClaimArgs{
			Stream:   StreamKey,
			Group:    ConsumerGroup,
			Consumer: consumerName,
			MinIdle:  claimMinIdleTime,
			Start:    start,
			Count:    10,
		}).Result()
		if err != nil || len(msgs) == 0 {
			return
		}

		for _, msg := range msgs {
			wp.handleMessage(ctx, consumerName, msg)
		}

		if nextStart == "0-0" || nextStart == start {
			return
		}
		start = nextStart
	}
}

func (wp *WorkerPool) handleMessage(ctx context.Context, consumerName string, msg redis.XMessage) {
	entityType, _ := msg.Values["entity_type"].(string)
	entityIDRaw, _ := msg.Values["entity_id"].(string)
	attemptRaw, _ := msg.Values["attempt"].(string)

	entityID, err := strconv.ParseUint(entityIDRaw, 10, 64)
	if err != nil || entityID == 0 {
		_ = wp.ack(ctx, msg.ID)
		return
	}

	attempt, err := strconv.Atoi(attemptRaw)
	if err != nil || attempt < 1 {
		attempt = 1
	}

	jobCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	processErr := wp.processJob(jobCtx, entityType, entityID)
	cancel()

	if processErr == nil {
		_ = wp.ack(ctx, msg.ID)
		return
	}

	log.Printf("embeddings %s fallo procesando %s:%d (intento %d/%d): %v", consumerName, entityType, entityID, attempt, MaxRetries, processErr)

	if attempt >= MaxRetries {
		_ = wp.sendToDLQ(ctx, entityType, entityID, attempt, processErr.Error())
		_ = wp.ack(ctx, msg.ID)
		return
	}

	backoff := time.Duration(attempt) * 2 * time.Second
	select {
	case <-time.After(backoff):
	case <-ctx.Done():
		return
	}

	if err := wp.queue.enqueue(ctx, entityType, entityID, attempt+1); err != nil {
		log.Printf("embeddings %s error reencolando %s:%d: %v", consumerName, entityType, entityID, err)
		return
	}

	_ = wp.ack(ctx, msg.ID)
}

func (wp *WorkerPool) processJob(ctx context.Context, entityType string, entityID uint64) error {
	switch entityType {
	case EntityTypeCandidate:
		return wp.processCandidate(ctx, entityID)
	case EntityTypeJobOffer:
		return wp.processJobOffer(ctx, entityID)
	default:
		return nil
	}
}

func (wp *WorkerPool) processCandidate(ctx context.Context, authID uint64) error {
	data, err := wp.repo.GetCandidatePromptData(ctx, authID)
	if err != nil {
		return err
	}
	if data == nil {
		return nil
	}

	text := BuildCandidateEmbeddingText(*data)
	contentHash := ComputeContentHash(text)
	if data.HasBaseVector && data.ContentHash == contentHash {
		return nil
	}

	vec, err := wp.client.Embed(ctx, text)
	if err != nil {
		return err
	}

	return wp.repo.UpsertCandidateBaseVector(ctx, authID, contentHash, vec)
}

func (wp *WorkerPool) processJobOffer(ctx context.Context, jobOfferID uint64) error {
	data, err := wp.repo.GetJobOfferPromptData(ctx, jobOfferID)
	if err != nil {
		return err
	}
	if data == nil {
		return nil
	}

	text := BuildJobOfferEmbeddingText(*data)
	contentHash := ComputeContentHash(text)
	if data.HasEmbedding && data.ContentHash == contentHash {
		return nil
	}

	vec, err := wp.client.Embed(ctx, text)
	if err != nil {
		return err
	}

	return wp.repo.UpsertJobOfferVector(ctx, jobOfferID, contentHash, vec)
}

func (wp *WorkerPool) ack(ctx context.Context, msgID string) error {
	return wp.rd.XAck(ctx, StreamKey, ConsumerGroup, msgID).Err()
}

func (wp *WorkerPool) sendToDLQ(ctx context.Context, entityType string, entityID uint64, attempts int, reason string) error {
	return wp.rd.XAdd(ctx, &redis.XAddArgs{
		Stream: DeadLetterStreamKey,
		Values: map[string]any{
			"entity_type": entityType,
			"entity_id":   strconv.FormatUint(entityID, 10),
			"attempts":    strconv.Itoa(attempts),
			"error":       reason,
			"failed_at":   time.Now().UTC().Format(time.RFC3339),
		},
	}).Err()
}
