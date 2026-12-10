package sessionstorage

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

type LockStorage struct {
	r        *redis.Client
	lockTime time.Duration
}

func NewLockStorage(r *redis.Client) *LockStorage {
	t, err := time.ParseDuration(os.Getenv("LOCK_TIME"))
	if err != nil {
		panic(err)
	}
	return &LockStorage{
		r:        r,
		lockTime: t,
	}
}

func (s *LockStorage) SetLockWithRetry(ctx context.Context, key string) error {
	stepTime := 30 * time.Millisecond
	deadline := time.Now().Add(500 * time.Millisecond)
	for {
		err := s.SetLock(ctx, key)
		if err == nil {
			return nil
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(stepTime):
		}
	}
}

func (s *LockStorage) SetLock(ctx context.Context, key string) error {
	acquired, err := s.r.SetNX(ctx, key, struct{}{}, s.lockTime).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return fmt.Errorf("lock is already held for key %q; %w", key, err)
	}
	if !acquired {
		return fmt.Errorf("faled to acqureq %v", err)
	}
	return nil
}

func (s *LockStorage) Unlock(ctx context.Context, key string) {
	_, _ = s.r.Del(ctx, key).Result()
}
