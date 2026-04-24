package customer

import (
	"context"

	"github.com/google/uuid"
)

type Service interface {
	GetAll(ctx context.Context) ([]CustomerResponse, error)
	GetById(ctx context.Context, id uuid.UUID) (*CustomerResponse, error)
	Create(ctx context.Context, req CreateCustomerRequest) (*CustomerResponse, error)
	Update(ctx context.Context, id uuid.UUID, req UpdateCustomerRequest) (*CustomerResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetAll(ctx context.Context) ([]CustomerResponse, error) {
	customers, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	var res []CustomerResponse
	for _, c := range customers {
		res = append(res, ToResponse(c))
	}
	return res, nil
}

func (s *service) GetById(ctx context.Context, id uuid.UUID) (*CustomerResponse, error) {
	customer, err := s.repo.GetById(ctx, id)
	if err != nil {
		return nil, err
	}

	res := ToResponse(*customer)
	return &res, nil
}

func (s *service) Create(ctx context.Context, req CreateCustomerRequest) (*CustomerResponse, error) {
	customer := ToCustomer(req)
	err := s.repo.Create(ctx, &customer)
	if err != nil {
		return nil, err
	}

	res := ToResponse(customer)
	return &res, nil
}

func (s *service) Update(ctx context.Context, id uuid.UUID, req UpdateCustomerRequest) (*CustomerResponse, error) {
	customer, err := s.repo.GetById(ctx, id)
	if err != nil {
		return nil, err
	}

	UpdateEntityFromRequest(customer, req)
	err = s.repo.Update(ctx, customer)
	if err != nil {
		return nil, err
	}

	res := ToResponse(*customer)
	return &res, nil
}

func (s *service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}
