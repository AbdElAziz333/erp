package customer

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	GetAll(ctx context.Context) ([]Customer, error)
	GetById(ctx context.Context, id uuid.UUID) (*Customer, error)
	GetByEmail(ctx context.Context, email string) (*Customer, error)
	Create(ctx context.Context, customer *Customer) error
	Update(ctx context.Context, customer *Customer) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (repo *repository) GetAll(ctx context.Context) ([]Customer, error) {
	var customers []Customer
	result := repo.db.WithContext(ctx).Find(&customers)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, errors.New("customers not found")
	}
	return customers, nil
}

func (repo *repository) GetById(ctx context.Context, id uuid.UUID) (*Customer, error) {
	var customer Customer
	result := repo.db.WithContext(ctx).First(&customer, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &customer, nil
}

func (repo *repository) GetByEmail(ctx context.Context, email string) (*Customer, error) {
	var customer Customer
	result := repo.db.WithContext(ctx).Where("email = ?", email).First(&customer)
	if result.Error != nil {
		return nil, result.Error
	}
	return &customer, nil
}

func (repo *repository) Create(ctx context.Context, customer *Customer) error {
	return repo.db.WithContext(ctx).Create(customer).Error
}

func (repo *repository) Update(ctx context.Context, customer *Customer) error {
	return repo.db.WithContext(ctx).Save(customer).Error
}

func (repo *repository) Delete(ctx context.Context, id uuid.UUID) error {
	return repo.db.WithContext(ctx).Delete(&Customer{}, id).Error
}
