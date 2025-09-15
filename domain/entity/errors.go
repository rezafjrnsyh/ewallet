package domain

import "errors"

var (
	ErrInvalidAmount    = errors.New("invalid amount")
	ErrInsufficientFund = errors.New("insufficient funds")
	ErrNotFound         = errors.New("not found")
)
