package orderv1

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ordermocks "github.com/horizoonn/factory-platform/order/internal/api/order/v1/mocks"
	"github.com/horizoonn/factory-platform/order/internal/domain"
	servicedto "github.com/horizoonn/factory-platform/order/internal/service/dto"
	"github.com/horizoonn/factory-platform/platform/pkg/logger"
	orderopenapi "github.com/horizoonn/factory-platform/shared/pkg/openapi/order/v1"
)

func TestHandler_CreateOrder(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	orderID := uuid.New()
	userID := uuid.New()
	partID := uuid.New()
	service := ordermocks.NewOrderService(t)
	service.EXPECT().
		CreateOrder(ctx, servicedto.CreateOrderRequest{
			UserID:  userID,
			PartIDs: []uuid.UUID{partID},
		}).
		Return(domain.Order{
			ID:         orderID,
			UserID:     userID,
			PartIDs:    []uuid.UUID{partID},
			TotalPrice: 42,
			Status:     domain.OrderStatusPendingPayment,
		}, nil).
		Once()
	handler := NewHandler(service, logger.NewNop())

	response, err := handler.CreateOrder(ctx, &orderopenapi.CreateOrderRequest{
		UserUUID:  userID,
		PartUuids: []uuid.UUID{partID},
	})

	require.NoError(t, err)
	created, ok := response.(*orderopenapi.CreateOrderResponse)
	require.True(t, ok)
	assert.Equal(t, orderID, created.OrderUUID)
	assert.InEpsilon(t, 42, created.TotalPrice, 0.0001)
}

func TestHandler_GetOrder(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	orderID := uuid.New()
	userID := uuid.New()
	partID := uuid.New()
	now := time.Now().UTC()
	service := ordermocks.NewOrderService(t)
	service.EXPECT().
		GetOrder(ctx, orderID).
		Return(domain.Order{
			ID:         orderID,
			UserID:     userID,
			PartIDs:    []uuid.UUID{partID},
			TotalPrice: 42,
			Status:     domain.OrderStatusPendingPayment,
			CreatedAt:  now,
			UpdatedAt:  now,
		}, nil).
		Once()
	handler := NewHandler(service, logger.NewNop())

	response, err := handler.GetOrder(ctx, orderopenapi.GetOrderParams{
		OrderUUID: orderID,
	})

	require.NoError(t, err)
	order, ok := response.(*orderopenapi.OrderDto)
	require.True(t, ok)
	assert.Equal(t, orderID, order.OrderUUID)
	assert.Equal(t, userID, order.UserUUID)
	assert.Equal(t, []uuid.UUID{partID}, order.PartUuids)
	assert.Equal(t, orderopenapi.OrderStatusPENDINGPAYMENT, order.Status)
}

func TestHandler_PayOrder(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	orderID := uuid.New()
	transactionID := uuid.New()
	service := ordermocks.NewOrderService(t)
	service.EXPECT().
		PayOrder(ctx, servicedto.PayOrderRequest{
			OrderID:       orderID,
			PaymentMethod: domain.PaymentMethodCard,
		}).
		Return(domain.Order{
			ID:            orderID,
			TransactionID: &transactionID,
			Status:        domain.OrderStatusPaid,
		}, nil).
		Once()
	handler := NewHandler(service, logger.NewNop())

	response, err := handler.PayOrder(
		ctx,
		&orderopenapi.PayOrderRequest{
			PaymentMethod: orderopenapi.PaymentMethodCARD,
		},
		orderopenapi.PayOrderParams{OrderUUID: orderID},
	)

	require.NoError(t, err)
	paid, ok := response.(*orderopenapi.PayOrderResponse)
	require.True(t, ok)
	assert.Equal(t, transactionID, paid.TransactionUUID)
}

func TestHandler_CancelOrder(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	orderID := uuid.New()
	service := ordermocks.NewOrderService(t)
	service.EXPECT().
		CancelOrder(ctx, orderID).
		Return(nil).
		Once()
	handler := NewHandler(service, logger.NewNop())

	response, err := handler.CancelOrder(
		ctx,
		orderopenapi.CancelOrderParams{OrderUUID: orderID},
	)

	require.NoError(t, err)
	_, ok := response.(*orderopenapi.CancelOrderNoContent)
	assert.True(t, ok)
}

func TestHandler_PropagatesServiceError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	orderID := uuid.New()
	service := ordermocks.NewOrderService(t)
	service.EXPECT().
		GetOrder(ctx, orderID).
		Return(domain.Order{}, domain.ErrNotFound).
		Once()
	handler := NewHandler(service, logger.NewNop())

	response, err := handler.GetOrder(
		ctx,
		orderopenapi.GetOrderParams{OrderUUID: orderID},
	)

	require.ErrorIs(t, err, domain.ErrNotFound)
	assert.Nil(t, response)
}
