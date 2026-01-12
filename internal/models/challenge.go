package models

// Challenge represents eco challenge
type Challenge struct {
	ID           string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Title        string  `gorm:"type:text;not null" json:"title"`
	Description  *string `gorm:"type:text" json:"description,omitempty"`
	TargetCups   int     `gorm:"not null;default:7" json:"target_cups"`
	RewardPoints int     `gorm:"not null;default:50" json:"reward_points"`
	DurationDays int     `gorm:"not null;default:7" json:"duration_days"`
	Icon         *string `gorm:"type:text;default:'trophy'" json:"icon,omitempty"`
}

func (Challenge) TableName() string {
	return "challenges"
}
