package invoice

import (
	"context"

	"github.com/google/uuid"
)

type Service interface {
	GetAll(ctx context.Context, userId uuid.UUID) ([]Response, error)
	GetById(ctx context.Context, userId uuid.UUID, id uuid.UUID) (*Response, error)
	GetInvoicePdf(ctx context.Context, userId uuid.UUID, id uuid.UUID) (*Response, error)
	Create(ctx context.Context, userId uuid.UUID, r *CreateRequest) (*Response, error)
	Update(ctx context.Context, userId uuid.UUID, id uuid.UUID, r *UpdateRequest) (*Response, error)
	InvoiceActions(ctx context.Context, userId uuid.UUID, id uuid.UUID) (*Response, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetAll(ctx context.Context, userId uuid.UUID) ([]Response, error) {
	return s.repo.FindAll(ctx, userId)
}

func (s *service) GetById(ctx context.Context, userId uuid.UUID, id uuid.UUID) (*Response, error) {
	return s.repo.FindById(ctx, userId, id)
}

func (s *service) GetInvoicePdf(ctx context.Context, userId uuid.UUID, id uuid.UUID) (*Response, error) {
	return s.repo.FindById(ctx, userId, id)
}

func (s *service) Create(ctx context.Context, userId uuid.UUID, r *CreateRequest) (*Response, error) {
	return s.repo.Create(ctx, userId, r)
}

func (s *service) Update(ctx context.Context, userId uuid.UUID, id uuid.UUID, r *UpdateRequest) (*Response, error) {
	return s.repo.FindById(ctx, userId, id)
}

func (s *service) InvoiceActions(ctx context.Context, userId uuid.UUID, id uuid.UUID) (*Response, error) {
	return s.repo.FindById(ctx, userId, id)
}