package repo

import (
	"EnergyProject/internal/model"
	sh "EnergyProject/internal/schemes"
	"context"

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
		return nil
	}
	db := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true})
	query := db.CreateInBatches(&values, min(len(values), 500))
	if err := query.Error; err != nil {
		return err
	}
	return nil
}

func (r *RepositoryMeasurementValue) Get(ctx context.Context, v *sh.FindMeasurementValue) ([]model.MeasurementValue, error) {
	var values []model.MeasurementValue
	db := r.db.WithContext(ctx)
	query := db.Model(&model.MeasurementValue{})
	query = query.Where("measurement_value.measurement_id = ?", v.MeasurementID)
	query = query.Where("measurement_value.granularity_id = ?", v.GranularityID)
	query = query.Where("measurement_value.energy_twin_id = ?", v.TwinId)
	query = query.Where("measurement_value.time BETWEEN ? AND ?", v.TimeFrom, v.TimeTo)
	query = query.Find(&values)
	if err := query.Error; err != nil {
		return nil, err
	}
	return values, nil
}
