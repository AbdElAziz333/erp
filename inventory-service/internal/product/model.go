package product

import (
	"time"

	"gorm.io/gorm"
)

type Product struct {
	ID string
	Name string
	Description string
	BasePrice float64
	CategoryID uint64
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt
}

type Stock struct {

}

type StockLedger struct {

}