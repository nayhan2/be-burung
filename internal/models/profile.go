package models

import (
	"time"
)

// Profile represents user profile
type Profile struct {
	ID             string    `gorm:"type:uuid;primaryKey" json:"id"`
	Email          *string   `gorm:"type:text;uniqueIndex" json:"email,omitempty"`
	Name           string    `gorm:"type:text;not null;default:'Pengguna Baru'" json:"name"`
	Password       string    `gorm:"type:text;not null" json:"-"`
	GreenPoints    int       `gorm:"not null;default:0" json:"green_points"`
	CupsSavedCount int       `gorm:"not null;default:0" json:"cups_saved_count"`
	Balance        float64   `gorm:"type:decimal(12,2);not null;default:50000.00" json:"balance"`
	MembershipTier string    `gorm:"type:text;not null;default:'Bronze'" json:"membership_tier"`
	AvatarURL      *string   `gorm:"type:text" json:"avatar_url,omitempty"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (Profile) TableName() string {
	return "profiles"
}
