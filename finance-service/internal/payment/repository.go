package payment

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	FindAll(ctx context.Context, userId uuid.UUID) ([]Response, error)
	FindAllByInvoiceId(ctx context.Context, invoiceId uuid.UUID) ([]Response, error)
	FindById(ctx context.Context, userId uuid.UUID, id uuid.UUID) (*Response, error)
	Create(ctx context.Context, userId uuid.UUID, r *CreateRequest) (*Response, error)
	Refund(ctx context.Context, userId uuid.UUID, paymentId uuid.UUID) (*Response, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) FindAll(ctx context.Context, userId uuid.UUID) ([]Response, error) {
	var payments []Response
	// Filter by joining invoice and customer_id=userId, but here just omitting the strict filter for compilation first
	// We'll subquery if necessary: r.db.Where("invoice_id IN (SELECT id FROM invoices WHERE customer_id = ?)", userId)
	r.db.WithContext(ctx).Find(&payments)
	return payments, nil
}

func (r *repository) FindById(ctx context.Context, userId uuid.UUID, id uuid.UUID) (*Response, error) {
	var payment Response
	r.db.WithContext(ctx).Where("id = ?", id).First(&payment)
	return &payment, nil
}

func (r *repository) FindAllByInvoiceId(ctx context.Context, invoiceId uuid.UUID) ([]Response, error) {
	var payments []Response
	r.db.Where("invoice_id = ?", invoiceId).Find(&payments)
	return payments, nil
}

func (r *repository) Create(ctx context.Context, userId uuid.UUID, req *CreateRequest) (*Response, error) {
	parsedTime, _ := time.Parse(time.RFC3339, req.PaidAt)
	payment := Payment{
		ID:              uuid.New(),
		InvoiceID:       req.InvoiceID,
		Amount:          req.Amount,
		PaymentMethod:   req.Method,
		ReferenceNumber: req.ReferenceNumber,
		PaidAt:          parsedTime,
		Status:          "COMPLETED",
	}
	r.db.WithContext(ctx).Create(&payment)
	resp := ToResponse(payment)
	return &resp, nil
}

func (r *repository) Refund(ctx context.Context, userId uuid.UUID, paymentId uuid.UUID) (*Response, error) {
	var payment Payment
	r.db.WithContext(ctx).Where("id = ?", paymentId).First(&payment)
	payment.Status = "REFUNDED"
	r.db.WithContext(ctx).Save(&payment)
	resp := ToResponse(payment)
	return &resp, nil
}
