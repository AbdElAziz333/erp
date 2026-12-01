package payment

import (
	"aziz.dev/finance/internal/invoice"
	"aziz.dev/finance/internal/journal"
	"time"

	"github.com/google/uuid"
)

type Payment struct {
	ID              uuid.UUID
	InvoiceID       uuid.UUID
	Invoice         *invoice.Invoice
	EntryID         uuid.UUID
	Entry           *journal.Entry
	Amount          float64
	PaymentMethod   string
	ReferenceNumber string
	PaidAt          time.Time
	Status          string `gorm:"default:completed"`
	CreatedAt       time.Time
}
