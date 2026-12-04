package model

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"time"
)

type Account struct {
	ID            string    `gorm:"type:uuid;primaryKey" json:"id"`
	OwnerName     string    `gorm:"size:120;not null" json:"owner_name"`
	AccountNumber string    `gorm:"size:32;uniqueIndex;not null" json:"account_number"`
	BalanceCents  int64     `gorm:"not null;default:0" json:"balance_cents"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (a *Account) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.NewString()
	}
	return nil
}
