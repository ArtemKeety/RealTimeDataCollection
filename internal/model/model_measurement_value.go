package model

import "time"

type MeasurementValue struct {
	ID            int64        `gorm:"primaryKey;autoIncrement;type:integer;column:id" json:"id"`
	Time          time.Time    `gorm:"default:CURRENT_TIMESTAMP;column:time" json:"time"`
	Value         float64      `gorm:"column:value" json:"value"`
	MeasurementID int64        `gorm:"column:measurement_id;not null;index" json:"measurement_id"`
	GranularityID int64        `gorm:"column:granularity_id;not null;index" json:"granularity_id"`
	TwinID        int64        `gorm:"column:energy_twin_id;not null;index" json:"energy_twin_id"`
	Measurement   *Measurement `gorm:"foreignKey:MeasurementID;references:ID;constraint:OnDelete:CASCADE" json:"measurement,omitempty"`
	Granularity   *Granularity `gorm:"foreignKey:GranularityID;references:ID;constraint:OnDelete:CASCADE" json:"granularity,omitempty"`
	Twin          *Twin        `gorm:"foreignKey:TwinID;references:ID;constraint:OnDelete:CASCADE" json:"twin,omitempty"`
}

func (MeasurementValue) TableName() string {
	return "measurement_value"
}
