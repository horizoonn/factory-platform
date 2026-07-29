package orderv1

import (
	"context"

	"github.com/horizoonn/factory-platform/order/internal/domain"
	orderopenapi "github.com/horizoonn/factory-platform/shared/pkg/openapi/order/v1"
)

func (h *Handler) CancelOrder(
	ctx context.Context,
	params orderopenapi.CancelOrderParams,
) (orderopenapi.CancelOrderRes, error) {
	if h.service == nil {
		return nil, domain.ErrNotImplemented
	}

	if err := h.service.CancelOrder(ctx, params.OrderUUID); err != nil {
		return nil, err
	}

	return &orderopenapi.CancelOrderNoContent{}, nil
}
