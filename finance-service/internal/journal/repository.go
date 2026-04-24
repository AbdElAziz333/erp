package journal

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	GetAll(ctx context.Context) ([]Response, error)
	GetById(ctx context.Context, id uuid.UUID) (*Response, error)
	Create(ctx context.Context, request *CreateRequest) error
	Update(ctx context.Context, request *UpdateRequest) error
	DeleteById(ctx context.Context, id uuid.UUID) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (repo *repository) GetAll(ctx context.Context) ([]Response, error) {
	var headers []Entry
	result := repo.db.WithContext(ctx).Find(&headers)
	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected == 0 {
		return nil, errors.New("journal entry not found")
	}

	var responses []Response
	for _, h := range headers {
		responses = append(responses, ToResponse(h))
	}

	return responses, nil
}

func (repo *repository) GetById(ctx context.Context, id uuid.UUID) (*Response, error) {
	var header Entry
	result := repo.db.WithContext(ctx).First(&header, id)
	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected == 0 {
		return nil, errors.New("journal entry not found")
	}

	r := ToResponse(header)

	return &r, nil
}

func (repo *repository) Create(ctx context.Context, request *CreateRequest) error {
	entry := Entry{
		ID:          uuid.New(),
		EntryDate:   request.EntryDate,
		Description: request.Description,
		SourceType:  request.SourceType,
		SourceID:    request.SourceID,
	}
	result := repo.db.WithContext(ctx).Create(&entry)
	return result.Error
}

func (repo *repository) Update(ctx context.Context, request *UpdateRequest) error {
	var entry Entry
	result := repo.db.WithContext(ctx).First(&entry, request.ID)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("journal entry not found")
	}

	entry.EntryDate = request.EntryDate
	entry.Description = request.Description
	entry.SourceType = request.SourceType
	entry.SourceID = request.SourceID

	result = repo.db.WithContext(ctx).Save(&entry)
	return result.Error
}

func (repo *repository) DeleteById(ctx context.Context, id uuid.UUID) error {
	result := repo.db.WithContext(ctx).Delete(&Entry{}, id)
	return result.Error
}
