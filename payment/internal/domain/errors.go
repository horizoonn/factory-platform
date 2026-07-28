package domain

import "errors"

var (
	ErrInvalidPaymentMethod = errors.New("invalid payment method")
	ErrOrderIDRequired      = errors.New("order id is required")
	ErrUserIDRequired       = errors.New("user id is required")
	ErrPaymentConflict      = errors.New("payment conflicts with existing payment")
)
