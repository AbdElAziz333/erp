package invoice

import (
	"aziz.dev/finance/internal/journal"
	"time"

	"github.com/google/uuid"
)

type Invoice struct {
	ID uuid.UUID
	EntryID uuid.UUID
	Entry *journal.Entry
	InvoiceNumber string
	CustomerID uuid.UUID
	Subtotal float64
	TaxAmount float64
	DueDate time.Time
	Status string
	CreatedAt time.Time
	UpdatedAt time.Time
}