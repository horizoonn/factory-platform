package paymentv1

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	paymentmocks "github.com/horizoonn/factory-platform/payment/internal/api/payment/v1/mocks"
	"github.com/horizoonn/factory-platform/payment/internal/domain"
	servicedto "github.com/horizoonn/factory-platform/payment/internal/service/dto"
	paymentpb "github.com/horizoonn/factory-platform/shared/pkg/proto/payment/v1"
)

func TestServer_PayOrder(t *testing.T) {
	orderID := uuid.MustParse("7d4a1f4f-07cc-48b2-b7c7-f6201f983001")
	userID := uuid.MustParse("7d4a1f4f-07cc-48b2-b7c7-f6201f983002")
	transactionID := uuid.MustParse("7d4a1f4f-07cc-48b2-b7c7-f6201f983003")
	serviceErr := errors.New("postgres unavailable")

	validRequest := func() *paymentpb.PayOrderRequest {
		return &paymentpb.PayOrderRequest{
			OrderUuid:     orderID.String(),
			UserUuid:      userID.String(),
			PaymentMethod: paymentpb.PaymentMethod_PAYMENT_METHOD_CARD,
		}
	}

	tests := []struct {
		name        string
		request     *paymentpb.PayOrderRequest
		serviceErr  error
		wantCode    codes.Code
		wantService bool
	}{
		{name: "success", request: validRequest(), wantCode: codes.OK, wantService: true},
		{
			name:     "invalid order uuid",
			request:  &paymentpb.PayOrderRequest{OrderUuid: "invalid", UserUuid: userID.String(), PaymentMethod: paymentpb.PaymentMethod_PAYMENT_METHOD_CARD},
			wantCode: codes.InvalidArgument,
		},
		{
			name:     "invalid user uuid",
			request:  &paymentpb.PayOrderRequest{OrderUuid: orderID.String(), UserUuid: "invalid", PaymentMethod: paymentpb.PaymentMethod_PAYMENT_METHOD_CARD},
			wantCode: codes.InvalidArgument,
		},
		{
			name:     "unspecified payment method",
			request:  &paymentpb.PayOrderRequest{OrderUuid: orderID.String(), UserUuid: userID.String()},
			wantCode: codes.InvalidArgument,
		},
		{
			name: "unknown payment method",
			request: &paymentpb.PayOrderRequest{
				OrderUuid:     orderID.String(),
				UserUuid:      userID.String(),
				PaymentMethod: paymentpb.PaymentMethod(999),
			},
			wantCode: codes.InvalidArgument,
		},
		{name: "service validation error", request: validRequest(), serviceErr: domain.ErrOrderIDRequired, wantCode: codes.InvalidArgument, wantService: true},
		{name: "payment conflict", request: validRequest(), serviceErr: domain.ErrPaymentConflict, wantCode: codes.AlreadyExists, wantService: true},
		{name: "context canceled", request: validRequest(), serviceErr: context.Canceled, wantCode: codes.Canceled, wantService: true},
		{name: "deadline exceeded", request: validRequest(), serviceErr: context.DeadlineExceeded, wantCode: codes.DeadlineExceeded, wantService: true},
		{name: "internal error", request: validRequest(), serviceErr: serviceErr, wantCode: codes.Internal, wantService: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := paymentmocks.NewPaymentService(t)
			if tt.wantService {
				serviceResult := servicedto.PayOrderResult{
					TransactionID: transactionID,
				}
				if tt.serviceErr != nil {
					serviceResult = servicedto.PayOrderResult{}
				}

				service.EXPECT().
					PayOrder(mock.Anything, servicedto.PayOrderInput{
						OrderID:       orderID,
						UserID:        userID,
						PaymentMethod: domain.PaymentMethodCard,
					}).
					Return(serviceResult, tt.serviceErr).
					Once()
			}
			server := NewServer(service)

			response, err := server.PayOrder(context.Background(), tt.request)

			require.Equal(t, tt.wantCode, status.Code(err))
			if tt.wantCode == codes.OK {
				require.NotNil(t, response)
				assert.Equal(t, transactionID.String(), response.GetTransactionUuid())
			} else {
				assert.Nil(t, response)
			}
		})
	}
}
