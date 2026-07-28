package payment

import (
	"context"
	"errors"
	"fmt"

	"github.com/horizoonn/factory-platform/payment/internal/domain"
	"github.com/horizoonn/factory-platform/payment/internal/repository/converter"
	"github.com/horizoonn/factory-platform/payment/internal/repository/model"
	postgrespool "github.com/horizoonn/factory-platform/platform/pkg/database/postgres/pool"
)

func (r *Repository) CreatePayment(
	ctx context.Context,
	payment domain.Payment,
) (domain.Payment, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	const query = `
		INSERT INTO platform.payments AS existing (
			transaction_id,
			order_id,
			user_id,
			payment_method
		)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (order_id) DO UPDATE
		SET payment_method = existing.payment_method
		WHERE existing.user_id = EXCLUDED.user_id
			AND existing.payment_method = EXCLUDED.payment_method
		RETURNING
			transaction_id,
			order_id,
			user_id,
			payment_method,
			created_at
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		payment.TransactionID,
		payment.OrderID,
		payment.UserID,
		string(payment.PaymentMethod),
	)

	var result model.Payment
	if err := result.Scan(row); err != nil {
		if errors.Is(err, postgrespool.ErrNoRows) {
			return domain.Payment{}, domain.ErrPaymentConflict
		}

		return domain.Payment{}, fmt.Errorf("scan created payment: %w", err)
	}

	createdPayment, err := converter.PaymentModelToDomain(result)
	if err != nil {
		return domain.Payment{}, fmt.Errorf(
			"convert created payment to domain: %w",
			err,
		)
	}

	return createdPayment, nil
}
