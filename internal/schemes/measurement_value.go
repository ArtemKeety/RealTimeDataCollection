package schemes

import (
	"time"
)

type MeasurementValue struct {
	Time          time.Time `json:"time" validate:"required"`
	Value         float64   `json:"value" validate:"required"`
	MeasurementID int64     `json:"measurement_id" validate:"required"`
	GranularityID int64     `json:"granularity_id" validate:"required"`
}

type MeasurementValueFull struct {
	MeasurementValue
	TwinId int64 `json:"twin_id" validate:"required"`
}

type FindMeasurementValue struct {
	TimeFrom      time.Time `json:"time_from" validate:"required"`
	TimeTo        time.Time `json:"time_to" validate:"required"`
	MeasurementID int64     `json:"measurement_id" validate:"required"`
	GranularityID int64     `json:"granularity_id" validate:"required"`
	TwinId        int64     `json:"twin_id" validate:"required"`
}
