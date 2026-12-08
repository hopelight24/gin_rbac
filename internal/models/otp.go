package models

import "time"

type OTP struct {
	Base
	Email     string    `gorm:"size:255;index;not null" json:"email"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	Code      string    `gorm:"size:10;not null" json:"code"`
	Purpose   string    `gorm:"size:50;index;not null" json:"purpose"`
	ExpiresAt time.Time `gorm:"index;not null" json:"expires_at"`
	Consumed  bool      `gorm:"default:false" json:"consumed"`
}
