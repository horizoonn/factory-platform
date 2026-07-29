package orderv1

import (
	"context"

	"github.com/horizoonn/factory-platform/order/internal/converter"
	"github.com/horizoonn/factory-platform/order/internal/domain"
	servicedto "github.com/horizoonn/factory-platform/order/internal/service/dto"
	orderopenapi "github.com/horizoonn/factory-platform/shared/pkg/openapi/order/v1"
)

func (h *Handler) PayOrder(
	ctx context.Context,
	req *orderopenapi.PayOrderRequest,
	params orderopenapi.PayOrderParams,
) (orderopenapi.PayOrderRes, error) {
	if h.service == nil {
		return nil, domain.ErrNotImplemented
	}

	paymentMethod, err := converter.PaymentMethodToDomain(req.PaymentMethod)
	if err != nil {
		return nil, err
	}

	order, err := h.service.PayOrder(ctx, servicedto.PayOrderRequest{
		OrderID:       params.OrderUUID,
		PaymentMethod: paymentMethod,
	})
	if err != nil {
		return nil, err
	}

	if order.TransactionID == nil {
		return nil, domain.ErrTransactionIDRequired
	}

	return &orderopenapi.PayOrderResponse{
		TransactionUUID: *order.TransactionID,
	}, nil
}
