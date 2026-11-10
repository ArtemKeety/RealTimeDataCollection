package repo

import (
	"EnergyProject/internal/model"
	sh "EnergyProject/internal/schemes"
	"context"
	"errors"

	"gorm.io/gorm"
)

type RepoGranularity struct {
	db *gorm.DB
}

func NewRepoGranularity(db *gorm.DB) *RepoGranularity {
	return &RepoGranularity{
		db: db,
	}
}

func (r *RepoGranularity) Create(ctx context.Context, input *sh.CreateGranularity) (*model.Granularity, error) {
	g := &model.Granularity{
		Name: input.Name,
	}
	query := r.db.WithContext(ctx).Create(g)
	err := query.Error
	switch {
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return nil, AlreadyExists
	case err != nil:
		return nil, err
	default:
		return g, nil
	}
}

func (r *RepoGranularity) Get(ctx context.Context, ID int64) (*model.Granularity, error) {
	g := &model.Granularity{}
	db := r.db.WithContext(ctx).Model(&model.Granularity{})
	query := db.First(g, ID)
	err := query.Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return nil, nil
	case err != nil:
		return nil, err
	default:
		return g, nil
	}
}

func (r *RepoGranularity) GetAll(ctx context.Context, cursor *sh.Cursor) ([]model.Granularity, error) {
	g := make([]model.Granularity, 0, cursor.Limit)
	query := r.db.WithContext(ctx).Model(&model.Granularity{})
	if cursor.ID != nil {
		query = query.Where("id < ?", *cursor.ID)
	}
	query = query.Order("id DESC").Limit(cursor.Limit).Find(&g)
	if err := query.Error; err != nil {
		return g, err
	}
	return g, nil
}

func (r *RepoGranularity) Delete(ctx context.Context, ID int64) error {
	db := r.db.WithContext(ctx)
	query := db.Delete(&model.Granularity{}, ID)
	if err := query.Error; err != nil {
		return err
	}
	if query.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *RepoGranularity) Update(ctx context.Context, input *model.Granularity) (*model.Granularity, error) {
	query := r.db.WithContext(ctx).Model(&model.Granularity{})
	query = query.Where("id = ?", input.ID).Select("name").Updates(input)
	if err := query.Error; err != nil {
		return nil, err
	}
	if query.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return input, nil
}
