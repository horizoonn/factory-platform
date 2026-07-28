package domain

import (
	"time"

	"github.com/google/uuid"
)

type Payment struct {
	TransactionID uuid.UUID
	OrderID       uuid.UUID
	UserID        uuid.UUID
	PaymentMethod PaymentMethod
	CreatedAt     time.Time
}
