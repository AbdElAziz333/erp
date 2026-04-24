package journal

import (
	"context"

	"github.com/google/uuid"
)

type Service interface {
	GetAll(ctx context.Context) ([]Response, error)
	GetById(ctx context.Context, id uuid.UUID) (*Response, error)
	Create(ctx context.Context, request *CreateRequest) error
	Update(ctx context.Context, request *UpdateRequest) error
	DeleteById(ctx context.Context, id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{
		repo: repo,
	}
}

func (s *service) GetAll(ctx context.Context) ([]Response, error) {
	return s.repo.GetAll(ctx)
}

func (s *service) GetById(ctx context.Context, id uuid.UUID) (*Response, error) {
	return s.repo.GetById(ctx, id)
}

func (s *service) Create(ctx context.Context, request *CreateRequest) error {
	return s.repo.Create(ctx, request)
}

func (s *service) Update(ctx context.Context, request *UpdateRequest) error {
	return s.repo.Update(ctx, request)
}

func (s *service) DeleteById(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteById(ctx, id)
}
