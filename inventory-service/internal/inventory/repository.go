package inventory

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	FindProducts(ctx context.Context) ([]Product, error)
	FindById(ctx context.Context, id uuid.UUID) (*Product, error)
	Create(ctx context.Context, product *Product) (*gorm.DB, error)
	Update(ctx context.Context, product *Product) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) FindProducts(ctx context.Context) ([]Product, error) {
	var products []Product

	if err := r.db.WithContext(ctx).Find(&products).Error; err != nil {
		return nil, err
	}

	return products, nil
}

func (r *repository) FindById(ctx context.Context, id uuid.UUID) (*Product, error) {
	var product Product

	if err := r.db.WithContext(ctx).First(&product, id).Error; err != nil {
		return nil, err
	}

	return &product, nil
}

func (r *repository) Create(ctx context.Context, product *Product) (*gorm.DB, error) {
	return r.db.WithContext(ctx).Create(product), nil
}

func (r *repository) Update(ctx context.Context, product *Product) error {
	return r.db.WithContext(ctx).Save(product).Error
}