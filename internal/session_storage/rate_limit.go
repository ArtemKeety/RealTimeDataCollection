package sessionstorage

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type RateLimitStorage struct {
	r *redis.Client
}

func NewRateLimitStorage(r *redis.Client) *RateLimitStorage {
	return &RateLimitStorage{
		r: r,
	}
}

func (s *RateLimitStorage) Get(ctx context.Context, key string) (int64, error) {
	res, err := s.r.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	a, err := strconv.ParseInt(res, 10, 64)
	if err != nil {
		return 0, err
	}
	return a, nil
}

func (s *RateLimitStorage) Inc(ctx context.Context, key string, t time.Duration) error {
	pipe := s.r.TxPipeline()
	pipe.SetNX(ctx, key, 0, t)
	pipe.Incr(ctx, key)
	_, err := pipe.Exec(ctx)
	if err != nil {
		return err
	}
	return nil
}
