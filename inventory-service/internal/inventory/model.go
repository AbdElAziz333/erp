package inventory

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Product struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name        string `gorm:"size:255;not null"`
	SKU string `gorm:"size:50;not null"`
	Description string `gorm:"size:2000;not null"`
	BasePrice   float64 `gorm:"type:numeric(10,2);not null"`
	LowStockThreshold uint64 `gorm:"default:10"`
	CategoryID  uint64 `gorm:"index;not null"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime"`
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

type Stock struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`
	ProductId uuid.UUID `gorm:"type:uuid"`
	QuantityOnHand int `gorm:"type:bigint;not null"`
	QuantityReserved int `gorm:"type:bigint; not null"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

type StockLedger struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`
	ChangeAmount int `gorm:"type:numeric(10,2);not null"`
	Reason string `gorm:"type:varchar"`
	ReferenceID uuid.UUID `gorm:"type:uuid;not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

func (p *Product) BeforeCreate(tx *gorm.DB) (err error) {
	p.ID = uuid.New()
	return
}