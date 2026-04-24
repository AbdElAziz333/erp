package account

import (
	"time"

	"github.com/google/uuid"
)

type Account struct {
	ID uuid.UUID
	Code string
	Name string
	AccountType string
	CreatedAt time.Time
	UpdatedAt time.Time
}