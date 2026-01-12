package models

import (
	"time"
)

// Transaction represents cup rental transaction
type Transaction struct {
	ID            string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID        string     `gorm:"type:uuid;not null" json:"user_id"`
	Profile       *Profile   `gorm:"foreignKey:UserID" json:"profile,omitempty"`
	CupID         *string    `gorm:"type:uuid" json:"cup_id,omitempty"`
	Cup           *Cup       `gorm:"foreignKey:CupID" json:"cup,omitempty"`
	MerchantID    *string    `gorm:"type:uuid" json:"merchant_id,omitempty"`
	Merchant      *Merchant  `gorm:"foreignKey:MerchantID" json:"merchant,omitempty"`
	Status        string     `gorm:"type:text;not null" json:"status"` // borrowed, returned
	DepositAmount float64    `gorm:"type:decimal(12,2);not null;default:20000.00" json:"deposit_amount"`
	PointsEarned  *int       `json:"points_earned,omitempty"`
	BorrowedAt    time.Time  `gorm:"autoCreateTime" json:"borrowed_at"`
	ReturnedAt    *time.Time `json:"returned_at,omitempty"`
}

func (Transaction) TableName() string {
	return "transactions"
}
