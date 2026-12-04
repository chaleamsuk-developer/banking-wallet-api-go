package model

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"time"
)

type LedgerEntry struct {
	ID          string    `gorm:"type:uuid;primaryKey" json:"id"`
	ReferenceID string    `gorm:"type:uuid;index;not null" json:"reference_id"`
	AccountID   string    `gorm:"type:uuid;index;not null" json:"account_id"`
	EntryType   string    `gorm:"size:20;not null" json:"entry_type"`
	AmountCents int64     `gorm:"not null" json:"amount_cents"`
	Description string    `gorm:"size:255" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

func (e *LedgerEntry) BeforeCreate(tx *gorm.DB) error {
	if e.ID == "" {
		e.ID = uuid.NewString()
	}
	if e.ReferenceID == "" {
		e.ReferenceID = uuid.NewString()
	}
	return nil
}
