package inventory

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service interface {
	GetProducts(ctx context.Context) ([]SimpleProductDto, error)
	GetProductById(ctx context.Context, id uuid.UUID) (*ProductDto, error)
	CreateProduct(ctx context.Context, request *CreateProductRequest) (*gorm.DB, error)
	UpdateProduct(ctx context.Context, request *UpdateProductRequest) error
	GetSKULedger(ctx context.Context) (*StockDto, error)
	Reserve(ctx context.Context) error
	LowStock(ctx context.Context) error
	StockReceive(ctx context.Context) error
	CommitStock(ctx context.Context) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{
		repo: repo,
	}
}

func (s *service) GetProducts(ctx context.Context) ([]SimpleProductDto, error) {
	products, err := s.repo.FindProducts(ctx)
	if err != nil {
		return nil, err
	}

	simpleProducts := make([]SimpleProductDto, 0, len(products))

	for _, product := range products {
		simpleProducts = append(simpleProducts, ProductToSimpleProductDto(product))
	}

	return simpleProducts, nil
}

func (s *service) GetProductById(ctx context.Context, id uuid.UUID) (*ProductDto, error) {
	product, err := s.repo.FindById(ctx, id)
	if err != nil {
		return nil, err
	}

	productDto := ProductToProductDto(*product)
	return &productDto, nil
}

func (s *service) CreateProduct(ctx context.Context, request *CreateProductRequest) (*gorm.DB, error) {
	product := CreateProductRequestToProduct(*request)
	
	id, err := s.repo.Create(ctx, &product)
	if err != nil {
		return nil, err
	}

	return id, nil
}

func (s *service) UpdateProduct(ctx context.Context, request *UpdateProductRequest) error {
	product, err := s.repo.FindById(ctx, request.ID)
	if err != nil {
		return err
	}

	if request.BasePrice != 0 {
		product.BasePrice = request.BasePrice
	}

	if request.CategoryID != 0 {
		product.CategoryID = request.CategoryID
	}

	if request.Description != "" {
		product.Description = request.Description
	}

	if request.Name != "" {
		product.Name = request.Name
	}

	err = s.repo.Update(ctx, product)
	if err != nil {
		return err
	}

	return nil
}

func (s *service) GetSKULedger(ctx context.Context) (*StockDto, error) {
	return nil, nil
}

func (s *service) Reserve(ctx context.Context) error {
	return nil
}

func (s *service) LowStock(ctx context.Context) error {
	return nil
}

func (s *service) StockReceive(ctx context.Context) error {
	return nil
}

func (s *service) CommitStock(ctx context.Context) error {
	return nil
}