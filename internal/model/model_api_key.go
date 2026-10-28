package model

import "time"

type ApiKey struct {
	ID        int64     `gorm:"primaryKey;autoIncrement;type:integer;column:id" json:"id"`
	ProfileID int64     `gorm:"column:profile_id;not null;uniqueIndex:idx_profile_company" json:"profile_id"`
	CompanyID int64     `gorm:"column:company_id;not null;uniqueIndex:idx_profile_company" json:"company_id"`
	HashKey   string    `gorm:"column:hash_key;unique;not null;type:varchar(255)" json:"-"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP;column:created_at" json:"created_at"`

	Profile *Profile `gorm:"foreignKey:ProfileID;references:ID;constraint:OnDelete:CASCADE" json:"profile,omitempty"`
	Company *Company `gorm:"foreignKey:CompanyID;references:ID;constraint:OnDelete:CASCADE" json:"company,omitempty"`
}

func (ApiKey) TableName() string {
	return "api_key"
}
