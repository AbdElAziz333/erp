package customer

import (
	"time"

	"github.com/google/uuid"
)

type CreateCustomerRequest struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
	Phone string `json:"phone" binding:"required"`
}

type UpdateCustomerRequest struct {
	Name  string `json:"name"`
	Email string `json:"email" binding:"omitempty,email"`
	Phone string `json:"phone"`
}

type CustomerResponse struct {
	ID        uuid.UUID
	Name      string
	Email     string
	Phone     string
	Active    bool
	CreatedAt time.Time
	/* Populated for /stats Only */
	OrderCount      uint64
	TotalOrderValue uint64
}

func ToResponse(customer Customer) CustomerResponse {
	return CustomerResponse{
		ID:              customer.ID,
		Name:            customer.Name,
		Email:           customer.Email,
		Phone:           customer.Phone,
		Active:          customer.Active,
		CreatedAt:       customer.CreatedAt,
		OrderCount:      0,
		TotalOrderValue: 0,
	}
}

func ToResponseWithStatus(customer Customer) CustomerResponse {
	return CustomerResponse{
		ID:              customer.ID,
		Name:            customer.Name,
		Email:           customer.Email,
		Phone:           customer.Phone,
		Active:          customer.Active,
		CreatedAt:       customer.CreatedAt,
		OrderCount:      0,
		TotalOrderValue: 0,
	}
}

func ToCustomer(request CreateCustomerRequest) Customer {
	return Customer{
		ID:        uuid.New(),
		Name:      request.Name,
		Email:     request.Email,
		Phone:     request.Phone,
		Active:    true,
		CreatedAt: time.Now(),
	}
}

func UpdateEntityFromRequest(entity *Customer, request UpdateCustomerRequest) {
	if request.Name != "" {
		entity.Name = request.Name
	}
	if request.Email != "" {
		entity.Email = request.Email
	}
	if request.Phone != "" {
		entity.Phone = request.Phone
	}
}
