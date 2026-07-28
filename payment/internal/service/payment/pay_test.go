package payment

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/horizoonn/factory-platform/payment/internal/domain"
	servicedto "github.com/horizoonn/factory-platform/payment/internal/service/dto"
	paymentmocks "github.com/horizoonn/factory-platform/payment/internal/service/mocks"
)

func TestService_PayOrder(t *testing.T) {
	tests := []struct {
		name    string
		req     servicedto.PayOrderInput
		want    servicedto.PayOrderResult
		wantErr error
	}{
		{
			name: "success card",
			req: servicedto.PayOrderInput{
				OrderID:       orderID,
				UserID:        userID,
				PaymentMethod: domain.PaymentMethodCard,
			},
			want: servicedto.PayOrderResult{
				TransactionID: transactionID,
			},
		},
		{
			name: "success sbp",
			req: servicedto.PayOrderInput{
				OrderID:       orderID,
				UserID:        userID,
				PaymentMethod: domain.PaymentMethodSBP,
			},
			want: servicedto.PayOrderResult{
				TransactionID: transactionID,
			},
		},
		{
			name: "success credit card",
			req: servicedto.PayOrderInput{
				OrderID:       orderID,
				UserID:        userID,
				PaymentMethod: domain.PaymentMethodCreditCard,
			},
			want: servicedto.PayOrderResult{
				TransactionID: transactionID,
			},
		},
		{
			name: "success investor money",
			req: servicedto.PayOrderInput{
				OrderID:       orderID,
				UserID:        userID,
				PaymentMethod: domain.PaymentMethodInvestorMoney,
			},
			want: servicedto.PayOrderResult{
				TransactionID: transactionID,
			},
		},
		{
			name: "error empty user id",
			req: servicedto.PayOrderInput{
				OrderID:       orderID,
				PaymentMethod: domain.PaymentMethodCard,
			},
			wantErr: domain.ErrUserIDRequired,
		},
		{
			name: "error empty order id",
			req: servicedto.PayOrderInput{
				UserID:        userID,
				PaymentMethod: domain.PaymentMethodCard,
			},
			wantErr: domain.ErrOrderIDRequired,
		},
		{
			name: "error invalid payment method",
			req: servicedto.PayOrderInput{
				UserID:        userID,
				OrderID:       orderID,
				PaymentMethod: domain.PaymentMethodUnknown,
			},
			wantErr: domain.ErrInvalidPaymentMethod,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, repository := newService(t, transactionID)
			if tt.wantErr == nil {
				repository.EXPECT().
					CreatePayment(mock.Anything, domain.Payment{
						TransactionID: transactionID,
						OrderID:       tt.req.OrderID,
						UserID:        tt.req.UserID,
						PaymentMethod: tt.req.PaymentMethod,
					}).
					Return(domain.Payment{
						TransactionID: transactionID,
						OrderID:       tt.req.OrderID,
						UserID:        tt.req.UserID,
						PaymentMethod: tt.req.PaymentMethod,
					}, nil).
					Once()
			}

			got, err := service.PayOrder(context.Background(), tt.req)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				assert.Equal(t, servicedto.PayOrderResult{}, got)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestService_PayOrder_ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	service, _ := newService(t, transactionID)

	got, err := service.PayOrder(ctx, validPayOrderInput())

	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, servicedto.PayOrderResult{}, got)
}

func TestService_PayOrder_Idempotent(t *testing.T) {
	repository := paymentmocks.NewRepository(t)
	generatedIDs := []uuid.UUID{transactionID, retryID}
	generatorCall := 0
	service := NewService(repository, func() (uuid.UUID, error) {
		id := generatedIDs[generatorCall]
		generatorCall++
		return id, nil
	})
	input := validPayOrderInput()
	storedPayment := domain.Payment{
		TransactionID: transactionID,
		OrderID:       input.OrderID,
		UserID:        input.UserID,
		PaymentMethod: input.PaymentMethod,
	}
	repository.EXPECT().
		CreatePayment(mock.Anything, domain.Payment{
			TransactionID: transactionID,
			OrderID:       input.OrderID,
			UserID:        input.UserID,
			PaymentMethod: input.PaymentMethod,
		}).
		Return(storedPayment, nil).
		Once()
	repository.EXPECT().
		CreatePayment(mock.Anything, domain.Payment{
			TransactionID: retryID,
			OrderID:       input.OrderID,
			UserID:        input.UserID,
			PaymentMethod: input.PaymentMethod,
		}).
		Return(storedPayment, nil).
		Once()

	first, err := service.PayOrder(context.Background(), input)
	require.NoError(t, err)

	second, err := service.PayOrder(context.Background(), input)
	require.NoError(t, err)

	assert.Equal(t, first.TransactionID, second.TransactionID)
}

func TestService_PayOrder_ConflictingExistingPayment(t *testing.T) {
	service, repository := newService(t, transactionID)
	input := validPayOrderInput()
	repository.EXPECT().
		CreatePayment(mock.Anything, mock.AnythingOfType("domain.Payment")).
		Return(domain.Payment{}, domain.ErrPaymentConflict).
		Once()

	got, err := service.PayOrder(context.Background(), input)

	require.ErrorIs(t, err, domain.ErrPaymentConflict)
	assert.Equal(t, servicedto.PayOrderResult{}, got)
}

func TestService_PayOrder_IDGeneratorError(t *testing.T) {
	generatorErr := errors.New("random source unavailable")
	repository := paymentmocks.NewRepository(t)
	service := NewService(repository, func() (uuid.UUID, error) {
		return uuid.Nil, generatorErr
	})

	got, err := service.PayOrder(context.Background(), validPayOrderInput())

	require.ErrorIs(t, err, generatorErr)
	assert.Equal(t, servicedto.PayOrderResult{}, got)
}

func TestService_PayOrder_IDGeneratorReturnsNil(t *testing.T) {
	repository := paymentmocks.NewRepository(t)
	service := NewService(repository, func() (uuid.UUID, error) {
		return uuid.Nil, nil
	})

	got, err := service.PayOrder(context.Background(), validPayOrderInput())

	require.EqualError(t, err, "generated transaction uuid is nil")
	assert.Equal(t, servicedto.PayOrderResult{}, got)
}
