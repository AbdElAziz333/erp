package journal

import (
	"aziz.dev/finance/internal/account"
	"time"

	"github.com/google/uuid"
)

type Entry struct {
	ID uuid.UUID
	SourceType string
	SourceID uuid.UUID
	Description string
	EntryDate time.Time
	Status string `gorm:"default:posted"`
	CreatedAt time.Time
}

type EntryLine struct {
	ID uuid.UUID
	Entry *Entry
	EntryID uuid.UUID
	Account *account.Account
	AccountID uuid.UUID
	Debit float64
	Credit float64
	Description string
	CreatedAt time.Time
}