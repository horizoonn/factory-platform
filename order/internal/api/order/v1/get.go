package orderv1

import (
	"context"
	"fmt"

	"github.com/horizoonn/factory-platform/order/internal/converter"
	"github.com/horizoonn/factory-platform/order/internal/domain"
	orderopenapi "github.com/horizoonn/factory-platform/shared/pkg/openapi/order/v1"
)

func (h *Handler) GetOrder(
	ctx context.Context,
	params orderopenapi.GetOrderParams,
) (orderopenapi.GetOrderRes, error) {
	if h.service == nil {
		return nil, domain.ErrNotImplemented
	}

	order, err := h.service.GetOrder(ctx, params.OrderUUID)
	if err != nil {
		return nil, err
	}

	dto, err := converter.OrderToOpenAPI(order)
	if err != nil {
		return nil, fmt.Errorf(
			"convert order with id=%s to openapi response: %w",
			order.ID,
			err,
		)
	}

	return dto, nil
}
