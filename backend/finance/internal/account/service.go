package account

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
	return &service{repo: repo}
}

func (s *service) GetAll(ctx context.Context) ([]Response, error) {
	accounts, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	var accountResponses []Response
	for _, acc := range accounts {
		accountResponses = append(accountResponses, ToResponse(acc))
	}

	return accountResponses, nil
}

func (s *service) GetById(ctx context.Context, id uuid.UUID) (*Response, error) {
	account, err := s.repo.GetById(ctx, id)
	if err != nil {
		return nil, err
	}

	o := ToResponse(*account)
	return &o, nil
}

func (s *service) Create(ctx context.Context, request *CreateRequest) error {
	account := FromCreateRequest(*request)
	s.repo.Create(ctx, &account)
	return nil
}

func (s *service) Update(ctx context.Context, request *UpdateRequest) error {
	account, err := s.repo.GetById(ctx, request.ID)
	if err != nil {
		return err
	}

	ApplyUpdate(account, *request)
	return s.repo.Update(ctx, account)
}

func (s *service) DeleteById(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteById(ctx, id)
}
