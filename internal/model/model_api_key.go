package model

import "time"

type ApiKey struct {
	ID        int64     `gorm:"primaryKey;autoIncrement;type:integer;column:id" json:"id"`
	ProfileID int64     `gorm:"column:profile_id;not null;index" json:"profile_id"`
	TwinID    int64     `gorm:"column:twin_id;not null;index" json:"twin_id"`
	HashKey   string    `gorm:"column:hash_key;uniqueIndex;not null;type:varchar(255)" json:"-"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP;column:created_at" json:"created_at"`

	Profile *Profile `gorm:"foreignKey:ProfileID;references:ID;constraint:OnDelete:CASCADE" json:"profile,omitempty"`
	Twin    *Twin    `gorm:"foreignKey:TwinID;references:ID;constraint:OnDelete:CASCADE" json:"energy_twin,omitempty"`
}

func (ApiKey) TableName() string {
	return "api_key"
}
