package repo

import (
	"EnergyProject/internal/model"
	sh "EnergyProject/internal/schemes"
	"context"
	"errors"

	"gorm.io/gorm"
)

type RepositoryMeasurement struct {
	db *gorm.DB
}

func NewRepositoryMeasurement(db *gorm.DB) *RepositoryMeasurement {
	return &RepositoryMeasurement{
		db: db,
	}
}

func (r *RepositoryMeasurement) Create(ctx context.Context, input *sh.CreateMeasurement) (*model.Measurement, error) {
	m := &model.Measurement{
		Name: input.Name,
	}
	query := r.db.WithContext(ctx).Create(m)
	err := query.Error
	switch {
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return nil, AlreadyExists
	case err != nil:
		return nil, err
	default:
		return m, nil
	}
}

func (r *RepositoryMeasurement) Get(ctx context.Context, ID int64) (*model.Measurement, error) {
	m := &model.Measurement{}
	db := r.db.WithContext(ctx).Model(&model.Measurement{})
	query := db.First(m, ID)
	err := query.Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return nil, nil
	case err != nil:
		return nil, err
	default:
		return m, nil
	}
}

func (r *RepositoryMeasurement) GetAll(ctx context.Context, cursor *sh.Cursor) ([]model.Measurement, error) {
	m := make([]model.Measurement, 0, cursor.Limit)
	query := r.db.WithContext(ctx).Model(&model.Measurement{})
	if cursor.ID != nil {
		query = query.Where("id < ?", *cursor.ID)
	}
	query = query.Order("id DESC").Limit(cursor.Limit).Find(&m)
	if err := query.Error; err != nil {
		return m, err
	}
	return m, nil
}

func (r *RepositoryMeasurement) Update(ctx context.Context, m *model.Measurement) (*model.Measurement, error) {
	query := r.db.WithContext(ctx).Model(&model.Measurement{})
	query = query.Where("id = ?", m.ID).Select("name").Updates(m)
	if err := query.Error; err != nil {
		return m, err
	}
	if query.RowsAffected == 0 {
		return m, gorm.ErrRecordNotFound
	}
	return m, nil
}

func (r *RepositoryMeasurement) Delete(ctx context.Context, ID int64) error {
	query := r.db.WithContext(ctx)
	query = query.Delete(&model.Measurement{}, ID)
	if err := query.Error; err != nil {
		return err
	}
	if query.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
