package product

import (
	"context"
)

type Service interface {
	CreateProduct(ctx context.Context, p *Product) error
	GetProductByID(ctx context.Context, id uint64) (*Product, error)
	GetAllProducts(ctx context.Context) ([]Product, error)
	UpdateProduct(ctx context.Context, p *Product) error
	DeleteProduct(ctx context.Context, id uint64) error

	CreateCategory(ctx context.Context, c *Category) error
	GetCategoryByID(ctx context.Context, id uint64) (*Category, error)
	GetAllCategories(ctx context.Context) ([]Category, error)
	UpdateCategory(ctx context.Context, c *Category) error
	DeleteCategory(ctx context.Context, id uint64) error

	GetStock(ctx context.Context, productID uint64) (*Stock, error)
	UpdateStock(ctx context.Context, productID uint64, quantity int32) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateProduct(ctx context.Context, p *Product) error {
	return s.repo.CreateProduct(ctx, p)
}

func (s *service) GetProductByID(ctx context.Context, id uint64) (*Product, error) {
	return s.repo.GetProductByID(ctx, id)
}

func (s *service) GetAllProducts(ctx context.Context) ([]Product, error) {
	return s.repo.GetAllProducts(ctx)
}

func (s *service) UpdateProduct(ctx context.Context, p *Product) error {
	return s.repo.UpdateProduct(ctx, p)
}

func (s *service) DeleteProduct(ctx context.Context, id uint64) error {
	return s.repo.DeleteProduct(ctx, id)
}

func (s *service) CreateCategory(ctx context.Context, c *Category) error {
	return s.repo.CreateCategory(ctx, c)
}

func (s *service) GetCategoryByID(ctx context.Context, id uint64) (*Category, error) {
	return s.repo.GetCategoryByID(ctx, id)
}

func (s *service) GetAllCategories(ctx context.Context) ([]Category, error) {
	return s.repo.GetAllCategories(ctx)
}

func (s *service) UpdateCategory(ctx context.Context, c *Category) error {
	return s.repo.UpdateCategory(ctx, c)
}

func (s *service) DeleteCategory(ctx context.Context, id uint64) error {
	return s.repo.DeleteCategory(ctx, id)
}

func (s *service) GetStock(ctx context.Context, productID uint64) (*Stock, error) {
	return s.repo.GetStockByProductID(ctx, productID)
}

func (s *service) UpdateStock(ctx context.Context, productID uint64, quantity int32) error {
	stock, err := s.repo.GetStockByProductID(ctx, productID)
	if err != nil {
		// If not found, create it
		stock = &Stock{
			ProductID: productID,
			Quantity:  quantity,
		}
	} else {
		stock.Quantity = quantity
	}
	return s.repo.UpdateStock(ctx, stock)
}
