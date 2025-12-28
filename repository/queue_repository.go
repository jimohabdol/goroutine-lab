package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

const (
	QueuePending = "jobs:pending"
	QueueDelayed = "jobs:delayed"
)

type QueueRepository interface {
	Push(jobID string) error
	Pop(timeout time.Duration) (string, error)
	PushDelayed(jobID string, delay time.Duration) error
	GetDelayedReady() ([]string, error)
}

type queueRepository struct {
	redis *redis.Client
	ctx   context.Context
}

func NewQueueRepository(redis *redis.Client) QueueRepository {
	return &queueRepository{
		redis: redis,
		ctx:   context.Background(),
	}
}

// add job ID to the pending queue
func (r *queueRepository) Push(jobID string) error {
	return r.redis.LPush(r.ctx, QueuePending, jobID).Err()
}

// BRPop blocks until a job is available and returns job ID
func (r *queueRepository) Pop(timeout time.Duration) (string, error) {
	result, err := r.redis.BRPop(r.ctx, timeout, QueuePending).Result()
	if err != nil {
		// nil error means no job is available
		if err == redis.Nil {
			return "", nil
		}
		return "", err
	}
	if len(result) < 2 {
		return "", redis.Nil
	}
	return result[1], nil
}

// schedule a job for retry after delay
func (r *queueRepository) PushDelayed(jobID string, delay time.Duration) error {
	score := time.Now().Add(delay).Unix()
	return r.redis.ZAdd(r.ctx, QueueDelayed, &redis.Z{
		Score:  float64(score),
		Member: jobID,
	}).Err()
}

func (r *queueRepository) GetDelayedReady() ([]string, error) {
	now := time.Now().Unix()
	result, err := r.redis.ZRangeByScore(r.ctx, QueueDelayed, &redis.ZRangeBy{
		Min: "0",
		Max: fmt.Sprintf("%d", now),
	}).Result()
	if err != nil {
		return nil, err
	}

	if len(result) > 0 {
		r.redis.ZRemRangeByScore(r.ctx, QueueDelayed, "0", fmt.Sprintf("%d", now))
	}

	return result, nil
}
