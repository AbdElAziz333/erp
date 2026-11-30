package invoice

import (
	"time"

	"github.com/google/uuid"
)

type CreateRequest struct {
	CustomerId  uuid.UUID `json:"customer_id"`
	TotalAmount float64   `json:"total_amount"`
	TaxAmount   float64   `json:"tax_amount"`
	DueDate     string    `json:"due_date"`
	/**
	 * Optional. If omitted, we auto-generate a readable invoice number.
	 */
	InvoiceNumber string `json:"invoice_number"`
}

type UpdateRequest struct {
	ID          uuid.UUID `json:"id"`
	CustomerId  uuid.UUID `json:"customer_id"`
	TotalAmount float64   `json:"total_amount"`
	TaxAmount   float64   `json:"tax_amount"`
	DueDate     string    `json:"due_date"`
	Status      string    `json:"status"`
}

type Response struct {
	ID              uuid.UUID `json:"id"`
	JournalHeaderId uuid.UUID `json:"journal_header_id"`
	InvoiceNumber   string    `json:"invoice_number"`
	CustomerId      uuid.UUID `json:"customer_id"`
	TotalAmount     float64   `json:"total_amount"`
	TaxAmount       float64   `json:"tax_amount"`
	DueDate         string    `json:"due_date"`
	Status          string    `json:"status"`
	CreatedAt       string    `json:"created_at"`
	UpdatedAt       string    `json:"updated_at"`
}

func ToInvoice(request CreateRequest) Invoice {
	parsedTime, _ := time.Parse(time.RFC3339, request.DueDate)
	return Invoice{
		ID:            uuid.New(),
		InvoiceNumber: request.InvoiceNumber,
		CustomerID:    request.CustomerId,
		Subtotal:      request.TotalAmount,
		TaxAmount:     request.TaxAmount,
		DueDate:       parsedTime,
		Status:        "draft",
	}
}

func ToResponse(invoice Invoice) Response {
	var journalHeaderId uuid.UUID // Default zero value if null
	if invoice.EntryID != uuid.Nil {
		journalHeaderId = invoice.EntryID
	}

	return Response{
		ID:              invoice.ID,
		JournalHeaderId: journalHeaderId,
		InvoiceNumber:   invoice.InvoiceNumber,
		CustomerId:      invoice.CustomerID,
		TotalAmount:     invoice.Subtotal,
		TaxAmount:       invoice.TaxAmount,
		DueDate:         invoice.DueDate.Format(time.RFC3339),
		Status:          invoice.Status,
		CreatedAt:       invoice.CreatedAt.String(),
		UpdatedAt:       invoice.UpdatedAt.String(),
	}
}
