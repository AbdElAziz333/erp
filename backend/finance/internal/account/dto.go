package account

import (
	"time"

	"github.com/google/uuid"
)

const (
	ASSET     = "ASSET"
	LIABILITY = "LIABILITY"
	EQUITY    = "EQUITY"
	REVENUE   = "REVENUE"
	EXPENSE   = "EXPENSE"
)

type CreateRequest struct {
	Code        string
	Name        string
	AccountType string
}

type UpdateRequest struct {
	ID          uuid.UUID
	Code        string
	Name        string
	AccountType string
}

type Response struct {
	ID          uuid.UUID
	Code        string
	Name        string
	AccountType string
	CreatedAt   time.Time
}

func FromCreateRequest(request CreateRequest) Account {
	return Account{
		Code:        request.Code,
		Name:        request.Name,
		AccountType: request.AccountType,
	}
}

func ToResponse(account Account) Response {
	return Response{
		ID:          account.ID,
		Code:        account.Code,
		Name:        account.Name,
		AccountType: account.AccountType,
		CreatedAt:   account.CreatedAt,
	}
}

func ApplyUpdate(account *Account, request UpdateRequest) {
	if request.Code != "" {
		account.Code = request.Code
	}
	if request.Name != "" {
		account.Name = request.Name
	}
	if request.AccountType != "" {
		account.AccountType = request.AccountType
	}
}
