package account

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	GetAll(ctx context.Context) ([]Account, error)
	GetById(ctx context.Context, id uuid.UUID) (*Account, error)
	Create(ctx context.Context, account *Account) error
	Update(ctx context.Context, account *Account) error
	DeleteById(ctx context.Context, id uuid.UUID) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (repo *repository) GetAll(ctx context.Context) ([]Account, error) {
	var accounts []Account
	result := repo.db.WithContext(ctx).Find(&accounts)
	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected == 0 {
		return nil, errors.New("account not found")
	}

	return accounts, nil
}

func (repo *repository) GetById(ctx context.Context, id uuid.UUID) (*Account, error) {
	var account *Account
	result := repo.db.WithContext(ctx).First(&account, "id = ?", id)
	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected == 0 {
		return nil, errors.New("account not found")
	}

	return account, nil
}

func (repo *repository) Create(ctx context.Context, account *Account) error {
	result := repo.db.WithContext(ctx).Create(account)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("account not found")
	}

	return nil
}

func (repo *repository) Update(ctx context.Context, account *Account) error {
	result := repo.db.WithContext(ctx).Save(account)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("account not found")
	}

	return nil
}

func (repo *repository) DeleteById(ctx context.Context, id uuid.UUID) error {
	result := repo.db.WithContext(ctx).Delete(&Account{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("account not found")
	}

	return nil
}