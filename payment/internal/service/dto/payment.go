package dto

import (
	"github.com/google/uuid"

	"github.com/horizoonn/factory-platform/payment/internal/domain"
)

type PayOrderInput struct {
	OrderID       uuid.UUID
	UserID        uuid.UUID
	PaymentMethod domain.PaymentMethod
}

type PayOrderResult struct {
	TransactionID uuid.UUID
}
