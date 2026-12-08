package sessionstorage

import (
	"context"
	"errors"
	"time"
)

var (
	exceeded = errors.New("refresh limit exceeded")
)

type SessionManager struct {
	storage *Storage
}

func NewSessionManager(storage *Storage) *SessionManager {
	return &SessionManager{
		storage: storage,
	}
}

func (s *SessionManager) WithLimit[T any](ctx context.Context, limit int64, key string, ttl time.Duration, fn func(ctx context.Context) (T, error)) (T, error) {
	var zero T
	lockKey := "lock:" + key
	if err := s.storage.Lock.SetLock(ctx, lockKey); err != nil {
		return zero, err
	}
	defer s.storage.Lock.Unlock(ctx, lockKey)
	limitKey := "limit:" + key
	countRequest, err := s.storage.Limit.Get(ctx, limitKey)
	if err != nil {
		return zero, err
	}
	if countRequest >= limit {
		return zero, exceeded
	}
	zero, err = fn(ctx)
	if err != nil {
		return zero, err
	}
	if err := s.storage.Limit.Inc(ctx, limitKey, ttl); err != nil {
		return zero, err
	}
	return zero, nil
}
