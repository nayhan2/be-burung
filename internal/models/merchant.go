package models

import (
	"time"
)

// Merchant represents cafe or dropbox location
type Merchant struct {
	ID            string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name          string    `gorm:"type:text;not null" json:"name"`
	LocationName  string    `gorm:"type:text;not null" json:"location_name"`
	Type          string    `gorm:"type:text;not null" json:"type"`                       // Cafe, DropBox
	Status        string    `gorm:"type:text;not null;default:'Available'" json:"status"` // Available, Full
	CupsAvailable int       `gorm:"not null;default:10" json:"cups_available"`
	Latitude      *float64  `gorm:"type:decimal(10,8)" json:"latitude,omitempty"`
	Longitude     *float64  `gorm:"type:decimal(11,8)" json:"longitude,omitempty"`
	ImageURL      *string   `gorm:"type:text" json:"image_url,omitempty"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (Merchant) TableName() string {
	return "merchants"
}
