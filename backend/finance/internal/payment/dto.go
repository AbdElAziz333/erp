package payment

import "github.com/google/uuid"

type Response struct {
	ID     string  `json:"id"`
	Amount float64 `json:"amount"`
	Method string  `json:"method"`
}

type CreateRequest struct {
	InvoiceID       uuid.UUID `json:"invoice_id"`
	Amount          float64   `json:"amount"`
	Method          string    `json:"method"`
	ReferenceNumber string    `json:"reference_number"`
	PaidAt          string    `json:"paid_at"`
}

type RefundRequest struct {
	ID uuid.UUID `json:"id"`
}

func ToResponse(payment Payment) Response {
	return Response{
		ID:     payment.ID.String(),
		Amount: payment.Amount,
		Method: payment.PaymentMethod,
	}
}
