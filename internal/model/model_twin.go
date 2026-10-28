package model

import "time"

type Twin struct {
	ID        int64     `gorm:"primaryKey;autoIncrement;type:integer;column:id" json:"id"`
	Name      string    `gorm:"not null;type:varchar(255);column:name;uniqueIndex:idx_twin_name_company" json:"name"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP;column:created_at" json:"created_at"`
	CompanyID int64     `gorm:"column:company_id;not null;uniqueIndex:idx_twin_name_company" json:"company_id"`
	Company   *Company  `gorm:"foreignKey:CompanyID;references:ID;constraint:OnDelete:CASCADE" json:"company,omitempty"`
}

func (Twin) TableName() string {
	return "energy_twin"
}
