package inventory

import (
	"time"

	"github.com/google/uuid"
)

type ProductResponse struct {
	ID                uuid.UUID `json:"id"`
	Name              string    `json:"name"`
	SKU               string    `json:"sku"`
	Description       string    `json:"description"`
	BasePrice         float64   `json:"base_price"`
	LowStockThreshold int       `json:"low_stock_threshold"`
	CreatedAt         time.Time `json:"created_at"`
}

type SimpleProductResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	SKU         string    `json:"sku"`
	Description string    `json:"description"`
	BasePrice   float64   `json:"base_price"`
}

type CreateProductRequest struct {
	Name              string  `json:"name" binding:"required"`
	SKU               string  `json:"sku" binding:"required"`
	Description       string  `json:"description" binding:"required"`
	BasePrice         float64 `json:"base_price" binding:"required"`
	LowStockThreshold *int    `json:"low_stock_threshold,omitempty"`
}

type UpdateProductRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	BasePrice   float64 `json:"base_price"`
}

type StockResponse struct {
	SKU       string `json:"sku"`
	Total     int    `json:"total"`
	Reserved  int    `json:"reserved"`
	Available int    `json:"available"`
}

type LedgerEntryResponse struct {
	ID            uuid.UUID `json:"id"`
	ChangeAmount  int       `json:"change_amount"`
	BalanceAfter  int       `json:"balance_after"`
	Reason        string    `json:"reason"`
	ReferenceID   uuid.UUID `json:"reference_id"`
	CreatedAt     time.Time `json:"created_at"`
}

type LowStockItemResponse struct {
	SKU               string `json:"sku"`
	Name              string `json:"name"`
	Available         int    `json:"available"`
	LowStockThreshold int    `json:"low_stock_threshold"`
}

type ReserveRequest struct {
	SKU         string    `json:"sku" binding:"required"`
	Quantity    int       `json:"quantity" binding:"required"`
	ReferenceID uuid.UUID `json:"reference_id" binding:"required"`
}

type AdjustRequest struct {
	SKU         string     `json:"sku" binding:"required"`
	Quantity    int        `json:"quantity" binding:"required"`
	ReferenceID *uuid.UUID `json:"reference_id,omitempty"`
}

type ReceiveRequest struct {
	SKU         string    `json:"sku" binding:"required"`
	Quantity    int       `json:"quantity" binding:"required"`
	ReferenceID uuid.UUID `json:"reference_id" binding:"required"`
}

type CommitRequest struct {
	SKU         string    `json:"sku" binding:"required"`
	Quantity    int       `json:"quantity" binding:"required"`
	ReferenceID uuid.UUID `json:"reference_id" binding:"required"`
}

type ReleaseRequest struct {
	SKU         string    `json:"sku" binding:"required"`
	Quantity    int       `json:"quantity" binding:"required"`
	ReferenceID uuid.UUID `json:"reference_id" binding:"required"`
}

func ProductToProductResponse(p Product) ProductResponse {
	return ProductResponse{
		ID:                p.ID,
		Name:              p.Name,
		SKU:               p.SKU,
		Description:       p.Description,
		BasePrice:         p.BasePrice,
		LowStockThreshold: p.LowStockThreshold,
		CreatedAt:         p.CreatedAt,
	}
}

func ProductToSimpleProductResponse(p Product) SimpleProductResponse {
	return SimpleProductResponse{
		ID:          p.ID,
		Name:        p.Name,
		SKU:         p.SKU,
		Description: p.Description,
		BasePrice:   p.BasePrice,
	}
}

func CreateProductRequestToProduct(r CreateProductRequest) Product {
	p := Product{
		Name:              r.Name,
		SKU:               r.SKU,
		Description:       r.Description,
		BasePrice:         r.BasePrice,
		LowStockThreshold: 10,
	}
	if r.LowStockThreshold != nil {
		p.LowStockThreshold = *r.LowStockThreshold
	}
	return p
}

func LedgerToResponse(l StockLedger) LedgerEntryResponse {
	return LedgerEntryResponse{
		ID:           l.ID,
		ChangeAmount: l.ChangeAmount,
		BalanceAfter: l.BalanceAfter,
		Reason:       string(l.Reason),
		ReferenceID:  l.ReferenceID,
		CreatedAt:    l.CreatedAt,
	}
}
