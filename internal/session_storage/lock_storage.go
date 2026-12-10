package sessionstorage

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"
	"uuid"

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

func (s *LockStorage) SetLockWithRetry(ctx context.Context, key string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()

	ticker := time.NewTicker(30 * time.Millisecond)
	defer ticker.Stop()

	for {
		token, err := s.SetLock(ctx, key)
		if err == nil {
			return token, nil
		}
		select {
		case <-ctx.Done():
			return "", err
		case <-ticker.C:
		}
	}
}

func (s *LockStorage) SetLock(ctx context.Context, key string) (string, error) {
	token := uuid.New().String()
	acquired, err := s.r.SetNX(ctx, key, token, s.lockTime).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return "", fmt.Errorf("lock is already held for key %q; %w", key, err)
	}
	if !acquired {
		return "", fmt.Errorf("faled to acqureq %v", err)
	}
	return token, nil
}

func (s *LockStorage) Unlock(ctx context.Context, key, token string) error {
	err := s.r.Watch(ctx, func(tx *redis.Tx) error {
		check, err := tx.Get(ctx, key).Result()
		if err != nil {
			return nil
		}
		if check != token {
			return nil
		}
		pipe := tx.TxPipeline()
		pipe.Del(ctx, key)
		_, err = pipe.Exec(ctx)
		if err != nil {
			return err
		}
		return nil
	}, key)

	return err
}
