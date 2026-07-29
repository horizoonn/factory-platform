package assembly

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/horizoonn/factory-platform/assembly/internal/domain"
	"github.com/horizoonn/factory-platform/assembly/internal/outbox"
	"github.com/horizoonn/factory-platform/assembly/internal/service/mocks"
)

func TestService_Assemble(t *testing.T) {
	tests := []struct {
		name       string
		setupMocks func(context.Context, *mocks.Outbox, *mocks.ShipAssembledEncoder)
		wantErr    error
	}{
		{
			name: "success",
			setupMocks: func(ctx context.Context, outboxMock *mocks.Outbox, encoder *mocks.ShipAssembledEncoder) {
				encoded := encodedShipAssembledFixture()
				encoder.EXPECT().
					Encode(expectedShipAssembledEvent()).
					Return(encoded, nil).
					Once()
				encoded.SourceEventID = orderPaidEventID
				outboxMock.EXPECT().
					Enqueue(ctx, encoded).
					Return(true, nil).
					Once()
			},
		},
		{
			name: "duplicate OrderPaid event",
			setupMocks: func(ctx context.Context, outboxMock *mocks.Outbox, encoder *mocks.ShipAssembledEncoder) {
				encoded := encodedShipAssembledFixture()
				encoder.EXPECT().
					Encode(expectedShipAssembledEvent()).
					Return(encoded, nil).
					Once()
				encoded.SourceEventID = orderPaidEventID
				outboxMock.EXPECT().
					Enqueue(ctx, encoded).
					Return(false, nil).
					Once()
			},
		},
		{
			name: "error encode ShipAssembled event",
			setupMocks: func(_ context.Context, _ *mocks.Outbox, encoder *mocks.ShipAssembledEncoder) {
				encoder.EXPECT().
					Encode(expectedShipAssembledEvent()).
					Return(outbox.Event{}, errEncoder).
					Once()
			},
			wantErr: errEncoder,
		},
		{
			name: "error enqueue outbox event",
			setupMocks: func(ctx context.Context, outboxMock *mocks.Outbox, encoder *mocks.ShipAssembledEncoder) {
				encoded := encodedShipAssembledFixture()
				encoder.EXPECT().
					Encode(expectedShipAssembledEvent()).
					Return(encoded, nil).
					Once()
				encoded.SourceEventID = orderPaidEventID
				outboxMock.EXPECT().
					Enqueue(ctx, encoded).
					Return(false, errOutbox).
					Once()
			},
			wantErr: errOutbox,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			outboxMock := mocks.NewOutbox(t)
			encoder := mocks.NewShipAssembledEncoder(t)
			service := newTestService(outboxMock, encoder)
			tt.setupMocks(ctx, outboxMock, encoder)

			err := service.Assemble(ctx, orderPaidFixture())
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}

			require.NoError(t, err)
		})
	}
}

func TestService_Assemble_ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	service := newTestService(
		mocks.NewOutbox(t),
		mocks.NewShipAssembledEncoder(t),
	)

	err := service.Assemble(ctx, orderPaidFixture())
	require.ErrorIs(t, err, context.Canceled)
}

func TestService_Assemble_ValidateOrderPaidEvent(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*domain.OrderPaidEvent)
		wantErr error
	}{
		{
			name: "event id is required",
			mutate: func(event *domain.OrderPaidEvent) {
				event.ID = uuid.Nil
			},
			wantErr: domain.ErrEventIDRequired,
		},
		{
			name: "order id is required",
			mutate: func(event *domain.OrderPaidEvent) {
				event.OrderID = uuid.Nil
			},
			wantErr: domain.ErrOrderIDRequired,
		},
		{
			name: "user id is required",
			mutate: func(event *domain.OrderPaidEvent) {
				event.UserID = uuid.Nil
			},
			wantErr: domain.ErrUserIDRequired,
		},
		{
			name: "transaction id is required",
			mutate: func(event *domain.OrderPaidEvent) {
				event.TransactionID = uuid.Nil
			},
			wantErr: domain.ErrTransactionIDRequired,
		},
		{
			name: "payment method is required",
			mutate: func(event *domain.OrderPaidEvent) {
				event.PaymentMethod = " "
			},
			wantErr: domain.ErrPaymentMethodRequired,
		},
		{
			name: "occurred at is required",
			mutate: func(event *domain.OrderPaidEvent) {
				event.OccurredAt = time.Time{}
			},
			wantErr: domain.ErrOccurredAtRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := newTestService(
				mocks.NewOutbox(t),
				mocks.NewShipAssembledEncoder(t),
			)
			event := orderPaidFixture()
			tt.mutate(&event)

			err := service.Assemble(context.Background(), event)

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestService_Assemble_IDGeneratorError(t *testing.T) {
	service := NewService(
		mocks.NewOutbox(t),
		mocks.NewShipAssembledEncoder(t),
		func() (uuid.UUID, error) {
			return uuid.Nil, errIDGenerator
		},
	)

	err := service.Assemble(context.Background(), orderPaidFixture())

	require.ErrorIs(t, err, errIDGenerator)
}

func TestService_Assemble_NilGeneratedID(t *testing.T) {
	service := NewService(
		mocks.NewOutbox(t),
		mocks.NewShipAssembledEncoder(t),
		func() (uuid.UUID, error) {
			return uuid.Nil, nil
		},
	)

	err := service.Assemble(context.Background(), orderPaidFixture())

	require.Error(t, err)
	assert.EqualError(t, err, "generated ShipAssembled event uuid is nil")
}
