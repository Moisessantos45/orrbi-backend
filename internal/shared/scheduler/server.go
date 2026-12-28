package scheduler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/hibiken/asynq"
)

const (
	TaskMatchSuggestions   = "job:match_suggestions"
	TaskSendMatchEmail     = "job:send_match_email"
	TaskCloseExpiredOffers = "job:close_expired_offers"

	DefaultConcurrency      = 2
	DefaultJobMaxRetry      = 3
	DefaultJobTimeout       = 5 * time.Minute
	DefaultSuggestionsCron  = "0 9 * * 1"
	DefaultCloseExpiredCron = "10 0 * * *"
)

type JobFunc func(ctx context.Context) error

type PeriodicJob struct {
	TaskType string
	CronSpec string
	MaxRetry int
	Timeout  time.Duration
	Handler  JobFunc
}

type AsynqServer struct {
	asynqServer    *asynq.Server
	asynqScheduler *asynq.Scheduler
	asynqClient    *asynq.Client
	asynqRedisOpt  *asynq.RedisClientOpt
	mux            *asynq.ServeMux
}

func CronSpecFromEnv(envKey string, defaultSpec string) string {
	if v := strings.TrimSpace(os.Getenv(envKey)); v != "" {
		return v
	}
	return defaultSpec
}

func NewAsynqServer(asynqRedisOpt *asynq.RedisClientOpt, client *asynq.Client, concurrency int) *AsynqServer {
	if concurrency <= 0 {
		concurrency = DefaultConcurrency
	}
	if client == nil {
		client = NewAsynqClient(asynqRedisOpt)
	}

	return &AsynqServer{
		asynqServer: asynq.NewServer(asynqRedisOpt, asynq.Config{
			Concurrency: concurrency,
		}),
		asynqScheduler: asynq.NewScheduler(asynqRedisOpt, &asynq.SchedulerOpts{
			Location: time.Local,
		}),
		asynqClient:   client,
		asynqRedisOpt: asynqRedisOpt,
		mux:           asynq.NewServeMux(),
	}
}

func (a *AsynqServer) RegisterPeriodicJob(job PeriodicJob) error {
	taskType := strings.TrimSpace(job.TaskType)
	cronSpec := strings.TrimSpace(job.CronSpec)
	if taskType == "" || cronSpec == "" || job.Handler == nil {
		return errors.New("taskType, cronSpec y handler son obligatorios")
	}

	maxRetry := job.MaxRetry
	if maxRetry <= 0 {
		maxRetry = DefaultJobMaxRetry
	}
	timeout := job.Timeout
	if timeout <= 0 {
		timeout = DefaultJobTimeout
	}

	a.mux.HandleFunc(taskType, func(ctx context.Context, _ *asynq.Task) error {
		start := time.Now()
		log.Printf("[scheduler] iniciando %s", taskType)
		if err := job.Handler(ctx); err != nil {
			log.Printf("[scheduler] error en %s (%s): %v", taskType, time.Since(start).Round(time.Millisecond), err)
			return err
		}
		log.Printf("[scheduler] completado %s (%s)", taskType, time.Since(start).Round(time.Millisecond))
		return nil
	})

	task := asynq.NewTask(taskType, nil)
	entryID, err := a.asynqScheduler.Register(
		cronSpec,
		task,
		asynq.MaxRetry(maxRetry),
		asynq.Timeout(timeout),
		asynq.Unique(time.Hour),
	)
	if err != nil {
		return fmt.Errorf("register periodic job %s (%s): %w", taskType, cronSpec, err)
	}

	log.Printf("[scheduler] registrado %s con cron %q (entry=%s, tz=%s)", taskType, cronSpec, entryID, time.Local.String())
	return nil
}

func (a *AsynqServer) RegisterTaskHandler(taskType string, handler func(ctx context.Context, payload []byte) error) error {
	trimmed := strings.TrimSpace(taskType)
	if trimmed == "" || handler == nil {
		return errors.New("taskType y handler son obligatorios")
	}

	a.mux.HandleFunc(trimmed, func(ctx context.Context, t *asynq.Task) error {
		return handler(ctx, t.Payload())
	})
	return nil
}

func (a *AsynqServer) EnqueueJSON(taskType string, taskID string, payload any, maxRetry int, timeout time.Duration) error {
	trimmed := strings.TrimSpace(taskType)
	if trimmed == "" {
		return errors.New("taskType es obligatorio")
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal task payload %s: %w", trimmed, err)
	}

	if maxRetry <= 0 {
		maxRetry = DefaultJobMaxRetry
	}
	if timeout <= 0 {
		timeout = DefaultJobTimeout
	}

	opts := []asynq.Option{
		asynq.MaxRetry(maxRetry),
		asynq.Timeout(timeout),
	}
	if id := strings.TrimSpace(taskID); id != "" {
		opts = append(opts, asynq.TaskID(id))
	}

	_, err = a.asynqClient.Enqueue(asynq.NewTask(trimmed, raw), opts...)
	if errors.Is(err, asynq.ErrTaskIDConflict) {
		return nil
	}
	return err
}

func (a *AsynqServer) Start() error {
	if err := a.asynqServer.Start(a.mux); err != nil {
		return fmt.Errorf("start asynq server: %w", err)
	}
	if err := a.asynqScheduler.Start(); err != nil {
		a.asynqServer.Shutdown()
		return fmt.Errorf("start asynq scheduler: %w", err)
	}
	log.Println("[scheduler] worker y scheduler de Asynq iniciados")
	return nil
}

func (a *AsynqServer) ClearTasksQueues() {
	inspector := asynq.NewInspector(a.asynqRedisOpt)
	defer inspector.Close()

	queues, err := inspector.Queues()
	if err != nil {
		log.Printf("[scheduler] error listando colas de Asynq: %v", err)
		return
	}

	total := 0
	for _, queue := range queues {
		deleted, err := inspector.DeleteAllScheduledTasks(queue)
		if err != nil {
			log.Printf("[scheduler] error limpiando tareas de %q: %v", queue, err)
		}
		total += deleted
	}

	log.Printf("[scheduler] tareas programadas eliminadas: %d", total)
}

func (a *AsynqServer) Shutdown() {
	if a.asynqScheduler != nil {
		a.asynqScheduler.Shutdown()
	}
	if a.asynqServer != nil {
		a.asynqServer.Shutdown()
	}
	if a.asynqClient != nil {
		_ = a.asynqClient.Close()
	}
}
