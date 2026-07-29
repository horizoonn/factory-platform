package paymentv1

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/horizoonn/factory-platform/order/internal/client/converter"
	"github.com/horizoonn/factory-platform/order/internal/domain"
	servicedto "github.com/horizoonn/factory-platform/order/internal/service/dto"
	paymentpb "github.com/horizoonn/factory-platform/shared/pkg/proto/payment/v1"
)

func (c *Client) PayOrder(
	ctx context.Context,
	req servicedto.PaymentRequest,
) (servicedto.PaymentResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	resp, err := c.client.PayOrder(ctx, &paymentpb.PayOrderRequest{
		OrderUuid:     req.OrderID.String(),
		UserUuid:      req.UserID.String(),
		PaymentMethod: converter.PaymentMethodToProto(req.PaymentMethod),
	})
	if err != nil {
		return servicedto.PaymentResponse{}, fmt.Errorf(
			"pay order grpc call: %w",
			mapGRPCError(err),
		)
	}

	transactionID, err := uuid.Parse(resp.GetTransactionUuid())
	if err != nil {
		return servicedto.PaymentResponse{}, fmt.Errorf("parse transaction uuid: %w", err)
	}
	if transactionID == uuid.Nil {
		return servicedto.PaymentResponse{}, fmt.Errorf(
			"parse transaction uuid: %w",
			domain.ErrTransactionIDRequired,
		)
	}

	return servicedto.PaymentResponse{
		TransactionID: transactionID,
	}, nil
}

func mapGRPCError(err error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return context.Canceled
	case errors.Is(err, context.DeadlineExceeded):
		return domain.ErrDependencyTimeout
	}

	switch status.Code(err) {
	case codes.Canceled:
		return context.Canceled
	case codes.DeadlineExceeded:
		return domain.ErrDependencyTimeout
	case codes.InvalidArgument:
		return errors.Join(domain.ErrDependencyInvalidResponse, err)
	case codes.AlreadyExists, codes.FailedPrecondition:
		return domain.ErrDependencyConflict
	case codes.Unavailable:
		return domain.ErrDependencyUnavailable
	default:
		return err
	}
}
