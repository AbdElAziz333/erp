package inventory

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LedgerReason string

const (
	ReasonSale LedgerReason = "SALE"
	ReasonPurchase LedgerReason = "PURCHASE"
	ReasonReturn LedgerReason = "RETURN"
	ReasonAdjustment LedgerReason = "ADJUSTMENT"
	ReasonReserve LedgerReason = "RESERVE"
	ReasonCommit LedgerReason = "COMMIT"
)

type Product struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name        string `gorm:"size:255;not null"`
	SKU string `gorm:"size:50;uniqueIndex;not null"`
	Description string `gorm:"type:text;not null"`
	BasePrice   float64 `gorm:"type:numeric(12,2);not null"`
	LowStockThreshold int `gorm:"default:10"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime"`
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

type Stock struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`
	ProductID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex"`
	Product Product `gorm:"foreignKey:ProductID"`
	QuantityOnHand int `gorm:"default:0;not null"`
	QuantityReserved int `gorm:"default:0;not null"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

type StockLedger struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`
	StockID uuid.UUID `gorm:"type:uuid;not null;index"`
	Stock Stock `gorm:"foreignKey:StockID"`
	ChangeAmount int `gorm:"not null"`
	BalanceAfter int `gorm:"not null"`
	Reason LedgerReason `gorm:"type:varchar(50);not null"`
	ReferenceID uuid.UUID `gorm:"type:uuid;not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

func (p *Product) BeforeCreate(tx *gorm.DB) (err error) {
	p.ID = uuid.New()
	return
}

func (s *Stock) BeforeCreate(tx *gorm.DB) (err error) {
	s.ID = uuid.New()
	return
}

func (l *StockLedger) BeforeCreate(tx *gorm.DB) (err error) {
	l.ID = uuid.New()
	return
}

func (Product) TableName() string     { return "product" }
func (Stock) TableName() string       { return "stock" }
func (StockLedger) TableName() string { return "stock_ledger" }