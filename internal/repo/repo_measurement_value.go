package repo

import (
	"EnergyProject/internal/model"
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RepositoryMeasurementValue struct {
	db *gorm.DB
}

func NewRepositoryMeasurementValue(db *gorm.DB) *RepositoryMeasurementValue {
	return &RepositoryMeasurementValue{
		db: db,
	}
}

func (r *RepositoryMeasurementValue) Add(ctx context.Context, values []model.MeasurementValue) error {
	if len(values) == 0 {
		return fmt.Errorf("len values is 0")
	}

	db := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true})
	query := db.CreateInBatches(&values, min(len(values), 500))
	if err := query.Error; err != nil {
		return err
	}
	return nil
}
