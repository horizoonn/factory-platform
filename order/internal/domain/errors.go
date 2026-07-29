package domain

import "errors"

var (
	ErrNotFound                  = errors.New("not found")
	ErrNotImplemented            = errors.New("not implemented")
	ErrOrderIDRequired           = errors.New("order id is required")
	ErrUserIDRequired            = errors.New("user id is required")
	ErrInvalidOrderStatus        = errors.New("invalid order status")
	ErrInvalidPaymentMethod      = errors.New("invalid payment method")
	ErrOrderAlreadyPaid          = errors.New("order already paid")
	ErrOrderCancelled            = errors.New("order is cancelled")
	ErrPartsNotFound             = errors.New("some parts not found")
	ErrEmptyParts                = errors.New("parts list is empty")
	ErrEventIDRequired           = errors.New("event id is required")
	ErrOccurredAtRequired        = errors.New("event occurred at is required")
	ErrInvalidBuildTime          = errors.New("invalid build time")
	ErrOrderUserMismatch         = errors.New("order user mismatch")
	ErrGeneratedIDRequired       = errors.New("generated id is required")
	ErrTransactionIDRequired     = errors.New("transaction id is required")
	ErrDependencyInvalidResponse = errors.New("invalid dependency response")
	ErrDependencyConflict        = errors.New("dependency conflict")
	ErrDependencyUnavailable     = errors.New("dependency unavailable")
	ErrDependencyTimeout         = errors.New("dependency timeout")
)
