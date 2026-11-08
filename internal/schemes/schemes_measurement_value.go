package schemes

import (
	"time"
)

type MeasurementValue struct {
	Time          time.Time `json:"time" validate:"required"`
	Value         float64   `json:"value" validate:"required"`
	MeasurementId int64     `json:"measurement_id" validate:"required"`
	GranularityId int64     `json:"granularity_id" validate:"required"`
}

type MeasurementValueFull struct {
	MeasurementValue
	TwinId int64 `json:"twin_id" validate:"required"`
}

type MeasurementValueOptional struct {
	MeasurementValue
	TwinId int64 `json:"-"`
}
