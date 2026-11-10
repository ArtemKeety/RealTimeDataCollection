package model

import "time"

type Company struct {
	ID        int64     `gorm:"primaryKey;autoIncrement;type:integer;column:id" json:"id"`
	Name      string    `gorm:"unique;not null;type:varchar(255);column:name" json:"name"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP;column:created_at" json:"created_at"`
	OwnerID   int64     `gorm:"column:owner_id;not null" json:"owner_id"`
	Profile   *Profile  `gorm:"foreignKey:OwnerID;references:ID;constraint:OnDelete:CASCADE" json:"profile,omitempty"`
}

func (Company) TableName() string {
	return "company"
}
