
package models

import (
	"time"
)

type AuthToken struct {
	Base
	UserID    int64          `gorm:"column:user_id;index" json:"user_id"`

	Token     string         `gorm:"type:text;not null;column:token;index" json:"token"`
	Device    *string        `gorm:"size:255;column:device" json:"device,omitempty"`
	IP        *string        `gorm:"size:100;column:ip" json:"ip,omitempty"`
	UserAgent string         `gorm:"type:text;column:user_agent" json:"user_agent"`

	ExpiresAt *time.Time     `gorm:"column:expires_at" json:"expires_at,omitempty"`
 

	// Relationship
	User User `gorm:"foreignKey:UserID;references:ID" json:"user"`
}
