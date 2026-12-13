package sessionstorage

import (
	"EnergyProject/internal/model"
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type IRateLimitStorage interface {
	Get(ctx context.Context, key string) (RateLimitState, error)
	Inc(ctx context.Context, key string, t time.Duration) error
}

type ILockStorage interface {
	SetLock(ctx context.Context, key string) (string, error)
	Unlock(ctx context.Context, key, token string) error
	SetLockWithRetry(ctx context.Context, key string) (string, error)
}

type IAuthSession interface {
	CreateSession(ctx context.Context, token string, m *model.Profile, d time.Duration) error
	Check(ctx context.Context, token string) (int64, error)
	Del(ctx context.Context, token string) error
}

type IMeasurementValueStorage interface {
	Enqueue(ctx context.Context, value *model.MeasurementValue) error
	EnqueueBatch(ctx context.Context, values []model.MeasurementValue) error
	ClaimBatch(ctx context.Context, key string) ([]model.MeasurementValue, error)
	Ack(ctx context.Context, key string) error
}

type Storage struct {
	Limit            IRateLimitStorage
	Lock             ILockStorage
	Auth             IAuthSession
	MeasurementValue IMeasurementValueStorage
}

func NewStorage(r *redis.Client) *Storage {
	return &Storage{
		Limit:            NewRateLimitStorage(r),
		Lock:             NewLockStorage(r),
		Auth:             NewAuthSession(r),
		MeasurementValue: NewMeasurementValue(r),
	}
}
