package inventory

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service interface {
	GetProducts(ctx context.Context) ([]SimpleProductResponse, error)
	GetProductById(ctx context.Context, id uuid.UUID) (*ProductResponse, error)
	CreateProduct(ctx context.Context, request *CreateProductRequest, userId string) (*ProductResponse, error)
	UpdateProduct(ctx context.Context, id uuid.UUID, request *UpdateProductRequest, userId string) error
	GetSKU(ctx context.Context, sku string) (*StockResponse, error)
	GetSKULedger(ctx context.Context, sku string) ([]LedgerEntryResponse, error)
	Reserve(ctx context.Context, req *ReserveRequest) error
	LowStock(ctx context.Context) ([]LowStockItemResponse, error)
	StockReceive(ctx context.Context, req *ReceiveRequest, userId string) error
	Adjust(ctx context.Context, req *AdjustRequest, userId string) error
	CommitStock(ctx context.Context, req *CommitRequest, userId string) error
	ReleaseStock(ctx context.Context, req *ReleaseRequest, userId string) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{
		repo: repo,
	}
}

func (s *service) GetProducts(ctx context.Context) ([]SimpleProductResponse, error) {
	products, err := s.repo.FindProducts(ctx)
	
	if err != nil {
		return nil, err
	}

	simpleProducts := make([]SimpleProductResponse, 0, len(products))

	for _, product := range products {
		simpleProducts = append(simpleProducts, ProductToSimpleProductResponse(product))
	}

	return simpleProducts, nil
}

func (s *service) GetProductById(ctx context.Context, id uuid.UUID) (*ProductResponse, error) {
	product, err := s.repo.FindById(ctx, id)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	resp := ProductToProductResponse(*product)

	return &resp, nil
}

func (s *service) CreateProduct(ctx context.Context, request *CreateProductRequest, userId string) (*ProductResponse, error) {
	product := CreateProductRequestToProduct(*request)

	if err := s.repo.CreateProductWithStock(ctx, &product); err != nil {
		return nil, err
	}

	resp := ProductToProductResponse(product)

	return &resp, nil
}

func (s *service) UpdateProduct(ctx context.Context, id uuid.UUID, request *UpdateProductRequest, userId string) error {
	product, err := s.repo.FindById(ctx, id)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}

	if request.Name != "" {
		product.Name = request.Name
	}

	if request.Description != "" {
		product.Description = request.Description
	}

	if request.BasePrice != 0 {
		product.BasePrice = request.BasePrice
	}

	return s.repo.Update(ctx, product)
}

func (s *service) GetSKU(ctx context.Context, sku string) (*StockResponse, error) {
	product, err := s.repo.FindBySKU(ctx, sku)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}

		return nil, err
	}

	stock, err := s.repo.FindStockByProductID(ctx, product.ID)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &StockResponse{
		SKU:       product.SKU,
		Total:     stock.QuantityOnHand,
		Reserved:  stock.QuantityReserved,
		Available: stock.QuantityOnHand - stock.QuantityReserved,
	}, nil
}

func (s *service) GetSKULedger(ctx context.Context, sku string) ([]LedgerEntryResponse, error) {
	product, err := s.repo.FindBySKU(ctx, sku)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	ledgers, err := s.repo.FindLedgerByProductID(ctx, product.ID)
	if err != nil {
		return nil, err
	}
	out := make([]LedgerEntryResponse, 0, len(ledgers))
	for _, l := range ledgers {
		out = append(out, LedgerToResponse(l))
	}
	return out, nil
}

func (s *service) Reserve(ctx context.Context, req *ReserveRequest) error {
	return s.repo.ReserveStock(ctx, req.SKU, req.Quantity, req.ReferenceID)
}

func (s *service) LowStock(ctx context.Context) ([]LowStockItemResponse, error) {
	rows, err := s.repo.FindLowStock(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]LowStockItemResponse, 0, len(rows))

	for _, row := range rows {
		avail := row.Stock.QuantityOnHand - row.Stock.QuantityReserved
		out = append(out, LowStockItemResponse{
			SKU:               row.Product.SKU,
			Name:              row.Product.Name,
			Available:         avail,
			LowStockThreshold: row.Product.LowStockThreshold,
		})
	}

	return out, nil
}

func (s *service) StockReceive(ctx context.Context, req *ReceiveRequest, userId string) error {
	return s.repo.ReceiveStock(ctx, req.SKU, req.Quantity, req.ReferenceID)
}

func (s *service) Adjust(ctx context.Context, req *AdjustRequest, userId string) error {
	ref := uuid.New()

	if req.ReferenceID != nil {
		ref = *req.ReferenceID
	}

	return s.repo.AdjustStock(ctx, req.SKU, req.Quantity, ref)
}

func (s *service) CommitStock(ctx context.Context, req *CommitRequest, userId string) error {
	return s.repo.CommitStock(ctx, req.SKU, req.Quantity, req.ReferenceID)
}

func (s *service) ReleaseStock(ctx context.Context, req *ReleaseRequest, userId string) error {
	return s.repo.ReleaseStock(ctx, req.SKU, req.Quantity, req.ReferenceID)
}
