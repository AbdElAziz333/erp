package product

import (
	"context"

	"gorm.io/gorm"
)

var mapper = NewMapper()

type Service interface {
	Get(ctx context.Context) ([]Product, error)
	GetById(ctx context.Context, id string) (*Product, error)
	Create(ctx context.Context, product *Product) (*gorm.DB, error)
	Update(ctx context.Context, product *Product) error
	DeleteById(ctx context.Context, id string) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) *service {
	return &service{
		repo: repo,
	}
}