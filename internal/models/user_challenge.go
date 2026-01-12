package models

import (
	"time"
)

// UserChallenge tracks user's progress in a challenge
type UserChallenge struct {
	ID              string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID          string     `gorm:"type:uuid;not null" json:"user_id"`
	Profile         *Profile   `gorm:"foreignKey:UserID" json:"profile,omitempty"`
	ChallengeID     string     `gorm:"type:uuid;not null" json:"challenge_id"`
	Challenge       *Challenge `gorm:"foreignKey:ChallengeID" json:"challenge,omitempty"`
	CurrentProgress int        `gorm:"not null;default:0" json:"current_progress"`
	Completed       bool       `gorm:"not null;default:false" json:"completed"`
	StartedAt       time.Time  `gorm:"autoCreateTime" json:"started_at"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
}

func (UserChallenge) TableName() string {
	return "user_challenges"
}
