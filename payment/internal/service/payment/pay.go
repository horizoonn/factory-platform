package payment

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/horizoonn/factory-platform/payment/internal/domain"
	servicedto "github.com/horizoonn/factory-platform/payment/internal/service/dto"
)

func (s *Service) PayOrder(
	ctx context.Context,
	input servicedto.PayOrderInput,
) (servicedto.PayOrderResult, error) {
	if err := ctx.Err(); err != nil {
		return servicedto.PayOrderResult{}, fmt.Errorf("pay order: %w", err)
	}

	if err := validateInput(input); err != nil {
		return servicedto.PayOrderResult{}, err
	}

	transactionID, err := s.idGenerator()
	if err != nil {
		return servicedto.PayOrderResult{}, fmt.Errorf(
			"generate transaction uuid: %w",
			err,
		)
	}
	if transactionID == uuid.Nil {
		return servicedto.PayOrderResult{}, errors.New(
			"generated transaction uuid is nil",
		)
	}

	payment, err := s.repository.CreatePayment(ctx, domain.Payment{
		TransactionID: transactionID,
		OrderID:       input.OrderID,
		UserID:        input.UserID,
		PaymentMethod: input.PaymentMethod,
	})
	if err != nil {
		return servicedto.PayOrderResult{}, fmt.Errorf(
			"create payment in repository: %w",
			err,
		)
	}

	return servicedto.PayOrderResult{
		TransactionID: payment.TransactionID,
	}, nil
}

func validateInput(input servicedto.PayOrderInput) error {
	if input.OrderID == uuid.Nil {
		return domain.ErrOrderIDRequired
	}

	if input.UserID == uuid.Nil {
		return domain.ErrUserIDRequired
	}

	if !input.PaymentMethod.Valid() {
		return domain.ErrInvalidPaymentMethod
	}

	return nil
}
