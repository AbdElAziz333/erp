package order

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Service interface {
	GetAll(ctx context.Context) ([]Response, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Response, error)
	Create(ctx context.Context, req CreateRequest) (*Response, error)
	Update(ctx context.Context, id uuid.UUID, req UpdateRequest) (*Response, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetAll(ctx context.Context) ([]Response, error) {
	orders, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	var res []Response
	for _, o := range orders {
		res = append(res, ToResponse(o))
	}
	return res, nil
}

func (s *service) GetByID(ctx context.Context, id uuid.UUID) (*Response, error) {
	order, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	res := ToResponse(*order)
	return &res, nil
}

func (s *service) Create(ctx context.Context, req CreateRequest) (*Response, error) {
	order := FromRequest(req)

	for _, reqItem := range req.Items {
		item := LineFromRequest(reqItem, order.ID)
		order.Items = append(order.Items, &item)
	}
	RecalculateTotal(&order)

	err := s.repo.Create(ctx, &order)
	if err != nil {
		return nil, err
	}

	res := ToResponse(order)
	return &res, nil
}

func (s *service) Update(ctx context.Context, id uuid.UUID, req UpdateRequest) (*Response, error) {
	order, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Currency != "" {
		order.Currency = req.Currency
	}
	if req.BillingAddress != "" {
		order.BillingAddress = req.BillingAddress
	}
	if req.ShippingAddress != "" {
		order.ShippingAddress = req.ShippingAddress
	}
	order.UpdatedAt = time.Now()

	err = s.repo.Update(ctx, order)
	if err != nil {
		return nil, err
	}

	res := ToResponse(*order)
	return &res, nil
}

func (s *service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteById(ctx, id)
}
