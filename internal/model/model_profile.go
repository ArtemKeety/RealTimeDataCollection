package model

import (
	"time"
)

type Profile struct {
	ID           int64     `gorm:"primaryKey;autoIncrement;type:integer;column:id" json:"id"`
	Login        string    `gorm:"unique;not null;type:varchar(255);column:login"  json:"login"`
	Email        string    `gorm:"unique;not null;type:varchar(255);column:email" json:"email"`
	PasswordHash string    `gorm:"column:password_hash;not null;type:varchar(255)" json:"-"`
	CreatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP;column:created_at" json:"created_at"`
	Active       bool      `gorm:"default:true; column:active" json:"-"`
	Admin        bool      `gorm:"default:false; column:admin" json:"-"`
}

func (Profile) TableName() string {
	return "profile"
}
