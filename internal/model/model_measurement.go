package model

import "time"

type Measurement struct {
	ID        int64     `gorm:"primaryKey;autoIncrement;type:integer;column:id" json:"id"`
	Name      string    `gorm:"unique;not null;type:varchar(255);column:name" json:"name"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP;column:created_at" json:"created_at"`
}

func (Measurement) TableName() string {
	return "measurement"
}
