package scheduler

import "github.com/hibiken/asynq"

func NewAsynqClient(asynqRedisOpt *asynq.RedisClientOpt) *asynq.Client {
	return asynq.NewClient(asynqRedisOpt)
}
