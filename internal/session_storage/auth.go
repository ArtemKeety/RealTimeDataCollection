package sessionstorage

import (
	"EnergyProject/internal/model"
	"EnergyProject/utils"
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	ID      = "ID"
	VERSION = "v"
)

type AuthSession struct {
	r *redis.Client
}

func NewAuthSession(r *redis.Client) *AuthSession {
	return &AuthSession{
		r: r,
	}
}

func (a *AuthSession) CreateSession(ctx context.Context, token string, m *model.Profile, d time.Duration) error {
	key := utils.SimpleHash(token)
	dict := map[string]any{
		ID:           m.ID,
		VERSION:      0,
		"created_at": time.Now().String(),
	}
	pipe := a.r.TxPipeline()
	pipe.HSet(ctx, key, dict)
	pipe.Expire(ctx, key, d)
	_, err := pipe.Exec(ctx)
	if err != nil {
		return err
	}
	return nil
}

func (s *AuthSession) Check(ctx context.Context, token string) (int64, error) {
	key := utils.SimpleHash(token)
	data, err := s.r.HGetAll(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	if len(data) == 0 {
		return 0, fmt.Errorf("not session")
	}
	id, err := strconv.ParseInt(data[ID], 10, 64)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (s *AuthSession) Del(ctx context.Context, token string) error {
	key := utils.SimpleHash(token)
	if _, err := s.r.Del(ctx, key).Result(); err != nil {
		return err
	}
	return nil
}
