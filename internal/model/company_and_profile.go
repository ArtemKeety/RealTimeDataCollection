package model

import (
	"time"
)

type ProfileCompany struct {
	ProfileID int64     `gorm:"primaryKey;column:profile_id;not null;index:idx_profile_company,priority:2" json:"profile_id"`
	CompanyID int64     `gorm:"primaryKey;column:company_id;not null;index:idx_profile_company,priority:1" json:"company_id"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP;column:created_at" json:"created_at"`

	Profile *Profile `gorm:"foreignKey:ProfileID;references:ID;constraint:OnDelete:CASCADE" json:"profile,omitempty"`
	Company *Company `gorm:"foreignKey:CompanyID;references:ID;constraint:OnDelete:CASCADE" json:"company,omitempty"`
}

func (ProfileCompany) TableName() string {
	return "profile_company"
}
