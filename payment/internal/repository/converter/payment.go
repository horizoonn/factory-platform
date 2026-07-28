package converter

import (
	"fmt"

	"github.com/horizoonn/factory-platform/payment/internal/domain"
	"github.com/horizoonn/factory-platform/payment/internal/repository/model"
)

func PaymentModelToDomain(payment model.Payment) (domain.Payment, error) {
	paymentMethod := domain.PaymentMethod(payment.PaymentMethod)
	if !paymentMethod.Valid() {
		return domain.Payment{}, fmt.Errorf(
			"invalid payment method %q: %w",
			payment.PaymentMethod,
			domain.ErrInvalidPaymentMethod,
		)
	}

	return domain.Payment{
		TransactionID: payment.TransactionID,
		OrderID:       payment.OrderID,
		UserID:        payment.UserID,
		PaymentMethod: paymentMethod,
		CreatedAt:     payment.CreatedAt,
	}, nil
}
