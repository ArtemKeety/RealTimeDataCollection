package repo

import (
	"context"

	"gorm.io/gorm"
)

type TransactionManager struct {
	db *gorm.DB
}

func NewTransactionManager(db *gorm.DB) *TransactionManager {
	return &TransactionManager{
		db: db,
	}
}

func (t *TransactionManager) With(ctx context.Context, fn func(ctx context.Context, repo *Repository) error) error {
	tx := t.db.WithContext(ctx).Begin()
	if err := tx.Error; err != nil {
		return err
	}
	defer tx.Rollback()
	repo := NewRepository(tx)
	if err := fn(ctx, repo); err != nil {
		return err
	}
	if err := tx.Commit().Error; err != nil {
		return err
	}
	return nil
}

func (t *TransactionManager) WithResult[T any](ctx context.Context, fn func(ctx context.Context, repo *Repository) (T, error)) (T, error) {
	var zero T
	tx := t.db.WithContext(ctx).Begin()
	if err := tx.Error; err != nil {
		return zero, err
	}
	defer tx.Rollback()
	repo := NewRepository(tx)
	answer, err := fn(ctx, repo)
	if err != nil {
		return zero, err
	}
	if err := tx.Commit().Error; err != nil {
		return zero, err
	}
	return answer, nil
}
