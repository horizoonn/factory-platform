package domain

import "errors"

var (
	ErrEventIDRequired       = errors.New("event id is required")
	ErrOrderIDRequired       = errors.New("order id is required")
	ErrUserIDRequired        = errors.New("user id is required")
	ErrPaymentMethodRequired = errors.New("payment method is required")
	ErrTransactionIDRequired = errors.New("transaction id is required")
	ErrOccurredAtRequired    = errors.New("event occurred at is required")
)
