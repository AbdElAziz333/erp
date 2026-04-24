package payment

import (
	"context"
	"finance-service/internal/invoice"
	"finance-service/internal/journal"

	"github.com/google/uuid"
)

type Service interface {
	GetAll(ctx context.Context, userId uuid.UUID) ([]Response, error)
	GetById(ctx context.Context, userId uuid.UUID, id uuid.UUID) (*Response, error)
	Create(ctx context.Context, userId uuid.UUID, r *CreateRequest) (*Response, error)
	Refund(ctx context.Context, userId uuid.UUID, paymentId uuid.UUID) (*Response, error)
}

type service struct {
	repo Repository
	journalRepo journal.Repository
	invoiceRepo invoice.Repository
}

func NewService(repo Repository, journalRepo journal.Repository, invoiceRepo invoice.Repository) Service {
	return &service{
		repo: repo,
		journalRepo: journalRepo,
		invoiceRepo: invoiceRepo,
	}
}

func (s *service) GetAll(ctx context.Context, userId uuid.UUID) ([]Response, error) {
	return s.repo.FindAll(ctx, userId)
}

func (s *service) GetById(ctx context.Context, userId uuid.UUID, id uuid.UUID) (*Response, error) {
	return s.repo.FindById(ctx, userId, id)
}

func (s *service) Create(ctx context.Context, userId uuid.UUID, r *CreateRequest) (*Response, error) {
	return s.repo.Create(ctx, userId, r)
}

func (s *service) Refund(ctx context.Context, userId uuid.UUID, paymentId uuid.UUID) (*Response, error) {
	return s.repo.Refund(ctx, userId, paymentId)
}
