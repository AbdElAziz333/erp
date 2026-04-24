package invoice

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

//    Optional<Invoice> findByInvoiceNumber(String invoiceNumber);

type Repository interface {
	FindAll(ctx context.Context, userId uuid.UUID) ([]Response, error)
	FindById(ctx context.Context, userId uuid.UUID, id uuid.UUID) (*Response, error)
	FindByInvoiceNumber(ctx context.Context, invoiceNumber string) (*Response, error)
	Create(ctx context.Context, userId uuid.UUID, r *CreateRequest) (*Response, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{
		db: db,
	}
}

func (r *repository) FindAll(ctx context.Context, userId uuid.UUID) ([]Response, error) {
	var invoices []Invoice
	res := r.db.WithContext(ctx).Where("customer_id = ?", userId).Find(&invoices)
	if res.Error != nil {
		return nil, res.Error
	}
	var responses []Response
	for _, inv := range invoices {
		responses = append(responses, ToResponse(inv))
	}
	return responses, nil
}

func (r *repository) FindById(ctx context.Context, userId uuid.UUID, id uuid.UUID) (*Response, error) {
	var invoice Invoice
	res := r.db.WithContext(ctx).Where("customer_id = ? AND id = ?", userId, id).First(&invoice)
	if res.Error != nil {
		return nil, res.Error
	}
	resp := ToResponse(invoice)
	return &resp, nil
}

func (r *repository) FindByInvoiceNumber(ctx context.Context, invoiceNumber string) (*Response, error) {
	var invoice Invoice
	res := r.db.WithContext(ctx).Where("invoice_number = ?", invoiceNumber).First(&invoice)
	if res.Error != nil {
		return nil, res.Error
	}
	resp := ToResponse(invoice)
	return &resp, nil
}

func (r *repository) Create(ctx context.Context, userId uuid.UUID, req *CreateRequest) (*Response, error) {
	req.CustomerId = userId // Force the customerId to be the passed userId
	invoice := ToInvoice(*req)
	res := r.db.WithContext(ctx).Create(&invoice)
	if res.Error != nil {
		return nil, res.Error
	}
	resp := ToResponse(invoice)
	return &resp, nil
}
