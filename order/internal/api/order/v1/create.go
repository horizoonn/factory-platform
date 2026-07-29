package orderv1

import (
	"context"

	"github.com/horizoonn/factory-platform/order/internal/domain"
	servicedto "github.com/horizoonn/factory-platform/order/internal/service/dto"
	orderopenapi "github.com/horizoonn/factory-platform/shared/pkg/openapi/order/v1"
)

func (h *Handler) CreateOrder(
	ctx context.Context,
	req *orderopenapi.CreateOrderRequest,
) (orderopenapi.CreateOrderRes, error) {
	if h.service == nil {
		return nil, domain.ErrNotImplemented
	}

	order, err := h.service.CreateOrder(ctx, servicedto.CreateOrderRequest{
		UserID:  req.UserUUID,
		PartIDs: req.PartUuids,
	})
	if err != nil {
		return nil, err
	}

	return &orderopenapi.CreateOrderResponse{
		OrderUUID:  order.ID,
		TotalPrice: order.TotalPrice,
	}, nil
}
