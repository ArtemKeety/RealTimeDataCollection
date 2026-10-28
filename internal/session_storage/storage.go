package sessionstorage

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type IRateLimitStorage interface {
	Get(ctx context.Context, key string) (int64, error)
	Inc(ctx context.Context, key string, t time.Duration) error
}

type ILockStorage interface {
	SetLock(ctx context.Context, key string) error
	Unlock(ctx context.Context, key string)
}

type Storage struct {
	Limit IRateLimitStorage
	Lock  ILockStorage
}

func NewStorage(r *redis.Client) *Storage {
	return &Storage{
		Limit: NewRateLimitStorage(r),
		Lock:  NewLockStorage(r),
	}
}
