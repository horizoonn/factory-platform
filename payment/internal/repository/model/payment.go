package model

import (
	"time"

	"github.com/google/uuid"

	postgrespool "github.com/horizoonn/factory-platform/platform/pkg/database/postgres/pool"
)

type Payment struct {
	TransactionID uuid.UUID
	OrderID       uuid.UUID
	UserID        uuid.UUID
	PaymentMethod string
	CreatedAt     time.Time
}

func (m *Payment) Scan(row postgrespool.Row) error {
	return row.Scan(
		&m.TransactionID,
		&m.OrderID,
		&m.UserID,
		&m.PaymentMethod,
		&m.CreatedAt,
	)
}
