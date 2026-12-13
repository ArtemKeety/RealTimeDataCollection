package sessionstorage

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type RateLimitState struct {
	Count int64
	TTL   time.Duration
}

type RateLimitStorage struct {
	r *redis.Client
}

func NewRateLimitStorage(r *redis.Client) *RateLimitStorage {
	return &RateLimitStorage{
		r: r,
	}
}

func (s *RateLimitStorage) Get(ctx context.Context, key string) (RateLimitState, error) {
	var limit RateLimitState
	pipe := s.r.TxPipeline()
	getCmd := pipe.Get(ctx, key)
	ttlCmd := pipe.TTL(ctx, key)
	_, err := pipe.Exec(ctx)
	switch {
	case errors.Is(err, redis.Nil):
		return limit, nil
	case err != nil:
		return limit, err
	}
	if ttl := ttlCmd.Val(); ttl > 0 {
		limit.TTL = ttl
	}
	count, err := strconv.ParseInt(getCmd.Val(), 10, 64)
	if err != nil {
		return limit, err
	}
	limit.Count = count
	return limit, nil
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
