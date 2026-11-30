package inventory

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	FindProducts(ctx context.Context) ([]Product, error)
	FindBySKU(ctx context.Context, sku string) (*Product, error)
	FindStockByProductID(ctx context.Context, productID uuid.UUID) (*Stock, error)
	FindById(ctx context.Context, id uuid.UUID) (*Product, error)
	Create(ctx context.Context, product *Product) error
	CreateProductWithStock(ctx context.Context, product *Product) error
	CreateStock(ctx context.Context, stock *Stock) error
	Update(ctx context.Context, product *Product) error
	UpdateStock(ctx context.Context, stock *Stock) error
	CreateLedger(ctx context.Context, ledger *StockLedger) error
	FindLowStock(ctx context.Context) ([]LowStockRow, error)
	FindLedgerByProductID(ctx context.Context, productID uuid.UUID) ([]StockLedger, error)

	ReserveStock(ctx context.Context, sku string, qty int, refID uuid.UUID) error
	ReleaseStock(ctx context.Context, sku string, qty int, refID uuid.UUID) error
	CommitStock(ctx context.Context, sku string, qty int, refID uuid.UUID) error
	ReceiveStock(ctx context.Context, sku string, qty int, refID uuid.UUID) error
	AdjustStock(ctx context.Context, sku string, delta int, refID uuid.UUID) error
}

type LowStockRow struct {
	Product Product
	Stock   Stock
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

	if err := r.db.WithContext(ctx).First(&product, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &product, nil
}

func (r *repository) FindBySKU(ctx context.Context, sku string) (*Product, error) {
	var product Product

	if err := r.db.WithContext(ctx).Where("sku = ?", sku).First(&product).Error; err != nil {
		return nil, err
	}

	return &product, nil
}

func (r *repository) FindStockByProductID(ctx context.Context, productID uuid.UUID) (*Stock, error) {
	var stock Stock

	if err := r.db.WithContext(ctx).Where("product_id = ?", productID).First(&stock).Error; err != nil {
		return nil, err
	}

	return &stock, nil
}

func (r *repository) Create(ctx context.Context, product *Product) error {
	return r.db.WithContext(ctx).Create(product).Error
}

func (r *repository) CreateProductWithStock(ctx context.Context, product *Product) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(product).Error; err != nil {
			return err
		}

		stock := &Stock{
			ProductID: product.ID,
		}

		return tx.Create(stock).Error
	})
}

func (r *repository) CreateStock(ctx context.Context, stock *Stock) error {
	return r.db.WithContext(ctx).Create(stock).Error
}

func (r *repository) Update(ctx context.Context, product *Product) error {
	return r.db.WithContext(ctx).Save(product).Error
}

func (r *repository) UpdateStock(ctx context.Context, stock *Stock) error {
	return r.db.WithContext(ctx).Save(stock).Error
}

func (r *repository) CreateLedger(ctx context.Context, ledger *StockLedger) error {
	return r.db.WithContext(ctx).Create(ledger).Error
}

func (r *repository) FindLowStock(ctx context.Context) ([]LowStockRow, error) {
	var stocks []Stock

	err := r.db.WithContext(ctx).
		Model(&Stock{}).
		Joins("JOIN product ON product.id = stock.product_id AND product.deleted_at IS NULL").
		Where("(stock.quantity_on_hand - stock.quantity_reserved) <= product.low_stock_threshold").
		Preload("Product").
		Find(&stocks).Error

	if err != nil {
		return nil, err
	}

	out := make([]LowStockRow, 0, len(stocks))

	for _, s := range stocks {
		out = append(out, LowStockRow{Product: s.Product, Stock: s})
	}

	return out, nil
}

func (r *repository) FindLedgerByProductID(ctx context.Context, productID uuid.UUID) ([]StockLedger, error) {
	var ledgers []StockLedger

	err := r.db.WithContext(ctx).
		Model(&StockLedger{}).
		Joins("JOIN stock ON stock.id = stock_ledger.stock_id").
		Where("stock.product_id = ?", productID).
		Order("stock_ledger.created_at DESC").
		Find(&ledgers).Error

	if err != nil {
		return nil, err
	}

	return ledgers, nil
}

func (r *repository) ReserveStock(ctx context.Context, sku string, qty int, refID uuid.UUID) error {
	if qty <= 0 {
		return ErrInvalidQuantity
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var product Product

		if err := tx.Where("sku = ?", sku).First(&product).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}

			return err
		}

		var stock Stock

		if err := tx.Where("product_id = ?", product.ID).First(&stock).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}

			return err
		}

		available := stock.QuantityOnHand - stock.QuantityReserved

		if available < qty {
			return ErrInsufficientAvailable
		}

		stock.QuantityReserved += qty

		if err := tx.Save(&stock).Error; err != nil {
			return err
		}

		ledger := &StockLedger{
			StockID:      stock.ID,
			ChangeAmount: qty,
			BalanceAfter: stock.QuantityOnHand,
			Reason:       ReasonReserve,
			ReferenceID:  refID,
		}

		return tx.Create(ledger).Error
	})
}

func (r *repository) ReleaseStock(ctx context.Context, sku string, qty int, refID uuid.UUID) error {
	if qty <= 0 {
		return ErrInvalidQuantity
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var product Product

		if err := tx.Where("sku = ?", sku).First(&product).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}

			return err
		}

		var stock Stock

		if err := tx.Where("product_id = ?", product.ID).First(&stock).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}

			return err
		}

		if stock.QuantityReserved < qty {
			return ErrInsufficientReserved
		}

		stock.QuantityReserved -= qty

		if err := tx.Save(&stock).Error; err != nil {
			return err
		}

		ledger := &StockLedger{
			StockID:      stock.ID,
			ChangeAmount: -qty,
			BalanceAfter: stock.QuantityOnHand,
			Reason:       ReasonReserve,
			ReferenceID:  refID,
		}

		return tx.Create(ledger).Error
	})
}

func (r *repository) CommitStock(ctx context.Context, sku string, qty int, refID uuid.UUID) error {
	if qty <= 0 {
		return ErrInvalidQuantity
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var product Product

		if err := tx.Where("sku = ?", sku).First(&product).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}

			return err
		}

		var stock Stock

		if err := tx.Where("product_id = ?", product.ID).First(&stock).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}

			return err
		}

		if stock.QuantityReserved < qty {
			return ErrInsufficientReserved
		}

		if stock.QuantityOnHand < qty {
			return ErrInsufficientAvailable
		}

		stock.QuantityOnHand -= qty
		stock.QuantityReserved -= qty

		if err := tx.Save(&stock).Error; err != nil {
			return err
		}

		ledger := &StockLedger{
			StockID:      stock.ID,
			ChangeAmount: -qty,
			BalanceAfter: stock.QuantityOnHand,
			Reason:       ReasonCommit,
			ReferenceID:  refID,
		}

		return tx.Create(ledger).Error
	})
}

func (r *repository) ReceiveStock(ctx context.Context, sku string, qty int, refID uuid.UUID) error {
	if qty <= 0 {
		return ErrInvalidQuantity
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var product Product

		if err := tx.Where("sku = ?", sku).First(&product).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}

			return err
		}

		var stock Stock

		if err := tx.Where("product_id = ?", product.ID).First(&stock).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}

			return err
		}

		stock.QuantityOnHand += qty

		if err := tx.Save(&stock).Error; err != nil {
			return err
		}

		ledger := &StockLedger{
			StockID:      stock.ID,
			ChangeAmount: qty,
			BalanceAfter: stock.QuantityOnHand,
			Reason:       ReasonPurchase,
			ReferenceID:  refID,
		}

		return tx.Create(ledger).Error
	})
}

func (r *repository) AdjustStock(ctx context.Context, sku string, delta int, refID uuid.UUID) error {
	if delta == 0 {
		return ErrInvalidQuantity
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var product Product
		if err := tx.Where("sku = ?", sku).First(&product).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}

			return err
		}

		var stock Stock

		if err := tx.Where("product_id = ?", product.ID).First(&stock).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}

			return err
		}

		newOnHand := stock.QuantityOnHand + delta
		if newOnHand < 0 {
			return ErrInsufficientAvailable
		}

		if newOnHand < stock.QuantityReserved {
			return ErrInvalidStockState
		}

		stock.QuantityOnHand = newOnHand
		if err := tx.Save(&stock).Error; err != nil {
			return err
		}

		ledger := &StockLedger{
			StockID:      stock.ID,
			ChangeAmount: delta,
			BalanceAfter: stock.QuantityOnHand,
			Reason:       ReasonAdjustment,
			ReferenceID:  refID,
		}
		
		return tx.Create(ledger).Error
	})
}
