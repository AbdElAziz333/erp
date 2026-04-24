package order

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	GetAll(ctx context.Context) ([]Order, error)
	GetById(ctx context.Context, id uuid.UUID) (*Order, error)
	GetAllByCustomerId(ctx context.Context, customerId uuid.UUID) ([]Order, error)
	Create(ctx context.Context, order *Order) error
	Update(ctx context.Context, order *Order) error
	DeleteById(ctx context.Context, id uuid.UUID) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (repo *repository) GetAll(ctx context.Context) ([]Order, error) {
	var orders []Order
	result := repo.db.WithContext(ctx).Preload("Customer").Preload("Items").Find(&orders)
	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected == 0 {
		return nil, errors.New("orders not found")
	}

	return orders, nil
}

func (repo *repository) GetById(ctx context.Context, id uuid.UUID) (*Order, error) {
	var order Order
	result := repo.db.WithContext(ctx).Preload("Customer").Preload("Items").First(&order, id)
	if result.Error != nil {
		return nil, result.Error
	}

	return &order, nil
}

func (repo *repository) GetAllByCustomerId(ctx context.Context, customerId uuid.UUID) ([]Order, error) {
	var orders []Order
	result := repo.db.WithContext(ctx).Preload("Customer").Preload("Items").Where("customer_id = ?", customerId).Find(&orders)
	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected == 0 {
		return nil, errors.New("orders not found")
	}

	return orders, nil
}

func (repo *repository) Create(ctx context.Context, order *Order) error {
	result := repo.db.WithContext(ctx).Create(order)
	return result.Error
}

func (repo *repository) Update(ctx context.Context, order *Order) error {
	result := repo.db.WithContext(ctx).Save(order)
	return result.Error
}

func (repo *repository) DeleteById(ctx context.Context, id uuid.UUID) error {
	result := repo.db.WithContext(ctx).Delete(&Order{}, id)
	return result.Error
}

/*
OrderItem
    List<OrderItem> findAllByOrder_Id(UUID orderId);

    Optional<OrderItem> findByIdAndOrder_Id(UUID itemId, UUID orderId);

Order
    long countByCustomer_Id(UUID customerId);

    List<Order> findAllByCustomer_IdOrderByOrderDateDesc(UUID customerId);

    @Query("SELECT DISTINCT o FROM Order o LEFT JOIN FETCH o.customer LEFT JOIN FETCH o.items WHERE o.customer.id = :customerId ORDER BY o.orderDate DESC")
    List<Order> findAllByCustomerIdWithItems(@Param("customerId") UUID customerId);

    @Query("SELECT DISTINCT o FROM Order o LEFT JOIN FETCH o.customer LEFT JOIN FETCH o.items WHERE o.id = :id")
    Optional<Order> findByIdWithItems(@Param("id") UUID id);

    @Query("SELECT DISTINCT o FROM Order o LEFT JOIN FETCH o.customer LEFT JOIN FETCH o.items ORDER BY o.orderDate DESC")
    List<Order> findAllWithItems();
*/
