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

func (s *SessionManager) WithLimitResult[T any](ctx context.Context, limit int64, key string, ttl time.Duration, fn func(ctx context.Context) (T, error)) (T, error) {
	var zero T
	lockKey := fmt.Sprintf("lock:%s", key)
	lockToken, err := s.storage.Lock.SetLockWithRetry(ctx, lockKey)
	if err != nil {
		return zero, err
	}
	defer s.storage.Lock.Unlock(ctx, lockKey, lockToken)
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

func (s *SessionManager) WithLimit(ctx context.Context, limit int64, key string, ttl time.Duration, fn func(ctx context.Context) error) error {
	lockKey := fmt.Sprintf("lock:%s", key)
	lockToken, err := s.storage.Lock.SetLockWithRetry(ctx, lockKey)
	if err != nil {
		return err
	}
	defer s.storage.Lock.Unlock(ctx, lockKey, lockToken)
	limitKey := fmt.Sprintf("limit:%s", key)
	countRequest, err := s.storage.Limit.Get(ctx, limitKey)
	if err != nil {
		return err
	}
	if countRequest >= limit {
		return exceeded
	}

	if err := fn(ctx); err != nil {
		return err
	}
	if err := s.storage.Limit.Inc(ctx, limitKey, ttl); err != nil {
		return err
	}
	return nil
}
