package queue

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"

	"scrumfather/internal/config"
	"scrumfather/internal/models"
)

const queueKey = "slack:reaction_events"

type Queue struct {
	client *redis.Client
}

func New(cfg *config.Config) *Queue {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       0,
	})
	return &Queue{client: client}
}

func (q *Queue) Enqueue(ctx context.Context, event models.ReactionEvent) error {
	job := models.QueueJob{
		Event:     event,
		Timestamp: time.Now(),
	}
	data, err := json.Marshal(job)
	if err != nil {
		return err
	}
	return q.client.LPush(ctx, queueKey, data).Err()
}

func (q *Queue) Dequeue(ctx context.Context) (*models.QueueJob, error) {
	result, err := q.client.BRPop(ctx, 5*time.Second, queueKey).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var job models.QueueJob
	if err := json.Unmarshal([]byte(result[1]), &job); err != nil {
		return nil, err
	}
	return &job, nil
}

func (q *Queue) Close() error {
	return q.client.Close()
}

func (q *Queue) Ping(ctx context.Context) error {
	return q.client.Ping(ctx).Err()
}
