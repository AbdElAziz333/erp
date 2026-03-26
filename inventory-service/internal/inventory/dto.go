package inventory

import (
	"time"

	"github.com/google/uuid"
)

type ProductDto struct {
	ID          uuid.UUID
	Name        string
	Description string
	BasePrice   float64
	CategoryID  uint64
	CreatedAt   time.Time
}

type SimpleProductDto struct {
	Name        string
	Description string
	BasePrice   float64
	CategoryID  uint64
}

type CreateProductRequest struct {
	Name        string
	Description string
	BasePrice   float64
	CategoryID  uint64
}

type UpdateProductRequest struct {
	ID          uuid.UUID
	Name        string
	Description string
	BasePrice   float64
	CategoryID  uint64
}

type StockDto struct {

}

type SimpleStockDto struct {
	
}

type CreateStockRequest struct {

}

func ProductToProductDto(p Product) ProductDto {
	return ProductDto{
		ID: p.ID,
		Name: p.Name,
		Description: p.Description,
		BasePrice: p.BasePrice,
		CategoryID: p.CategoryID,
		CreatedAt: p.CreatedAt,
	}
}

func ProductToSimpleProductDto(p Product) SimpleProductDto {
	return SimpleProductDto{
		Name: p.Name,
		Description: p.Description,
		BasePrice: p.BasePrice,
		CategoryID: p.CategoryID,
	}
}

func CreateProductRequestToProduct(r CreateProductRequest) Product {
	return Product{
		Name: r.Name,
		Description: r.Description,
		BasePrice: r.BasePrice,
		CategoryID: r.CategoryID,
	}
}