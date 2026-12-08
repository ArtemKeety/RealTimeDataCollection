package sessionstorage

import (
	"context"
	"errors"
	"fmt"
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
	lockKey := fmt.Sprintf("lock:%s", key)
	if err := s.storage.Lock.SetLock(ctx, lockKey); err != nil {
		return zero, err
	}
	defer s.storage.Lock.Unlock(ctx, lockKey)
	limitKey := fmt.Sprintf("limit:%s", key)
	countRequest, err := s.storage.Limit.Get(ctx, limitKey)
	if err != nil {
		return zero, err
	}
	if countRequest >= limit {
		return zero, exceeded
	}
	result, err := fn(ctx)
	if err != nil {
		return zero, err
	}
	if err := s.storage.Limit.Inc(ctx, limitKey, ttl); err != nil {
		return result, err
	}
	return result, nil
}
