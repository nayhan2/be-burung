package models

import (
	"time"
)

// Cup represents reusable cup
type Cup struct {
	ID         string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	QRCode     string    `gorm:"type:text;uniqueIndex;not null" json:"qr_code"`
	Status     string    `gorm:"type:text;not null;default:'available'" json:"status"` // available, borrowed, returned
	MerchantID *string   `gorm:"type:uuid" json:"merchant_id,omitempty"`
	Merchant   *Merchant `gorm:"foreignKey:MerchantID" json:"merchant,omitempty"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (Cup) TableName() string {
	return "cups"
}
