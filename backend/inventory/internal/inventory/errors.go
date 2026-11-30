package inventory

import "errors"

var (
	ErrNotFound               = errors.New("resource not found")
	ErrInsufficientAvailable  = errors.New("insufficient available quantity")
	ErrInsufficientReserved   = errors.New("insufficient reserved quantity")
	ErrInvalidQuantity   = errors.New("quantity must be positive")
	ErrInvalidStockState = errors.New("adjustment would leave reserved quantity exceeding on hand")
)
