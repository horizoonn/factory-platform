package orderpaid

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/horizoonn/factory-platform/platform/pkg/kafka"
	eventsv1 "github.com/horizoonn/factory-platform/shared/pkg/proto/events/v1"
)

func TestRecordToOrderPaidEvent(t *testing.T) {
	eventID := uuid.New()
	orderID := uuid.New()
	userID := uuid.New()
	transactionID := uuid.New()
	occurredAt := time.Date(2026, time.July, 29, 12, 0, 0, 0, time.UTC)

	payload, err := proto.Marshal(&eventsv1.OrderPaid{
		EventUuid:       eventID.String(),
		OrderUuid:       orderID.String(),
		UserUuid:        userID.String(),
		PaymentMethod:   "CARD",
		TransactionUuid: transactionID.String(),
		OccurredAt:      timestamppb.New(occurredAt),
	})
	require.NoError(t, err)

	event, err := recordToOrderPaidEvent(kafka.Record{
		Message: kafka.Message{Value: payload},
	})

	require.NoError(t, err)
	assert.Equal(t, eventID, event.ID)
	assert.Equal(t, orderID, event.OrderID)
	assert.Equal(t, userID, event.UserID)
	assert.Equal(t, "CARD", event.PaymentMethod)
	assert.Equal(t, transactionID, event.TransactionID)
	assert.Equal(t, occurredAt, event.OccurredAt)
}

func TestRecordToOrderPaidEvent_Validation(t *testing.T) {
	validMessage := func() *eventsv1.OrderPaid {
		return &eventsv1.OrderPaid{
			EventUuid:       uuid.NewString(),
			OrderUuid:       uuid.NewString(),
			UserUuid:        uuid.NewString(),
			PaymentMethod:   "CARD",
			TransactionUuid: uuid.NewString(),
			OccurredAt:      timestamppb.Now(),
		}
	}

	tests := []struct {
		name    string
		payload []byte
		mutate  func(*eventsv1.OrderPaid)
	}{
		{name: "malformed protobuf", payload: []byte{0xff}},
		{name: "missing event uuid", mutate: func(msg *eventsv1.OrderPaid) {
			msg.EventUuid = ""
		}},
		{name: "nil order uuid", mutate: func(msg *eventsv1.OrderPaid) {
			msg.OrderUuid = uuid.Nil.String()
		}},
		{name: "invalid user uuid", mutate: func(msg *eventsv1.OrderPaid) {
			msg.UserUuid = "not-a-uuid"
		}},
		{name: "missing transaction uuid", mutate: func(msg *eventsv1.OrderPaid) {
			msg.TransactionUuid = ""
		}},
		{name: "missing occurred at", mutate: func(msg *eventsv1.OrderPaid) {
			msg.OccurredAt = nil
		}},
		{name: "invalid occurred at", mutate: func(msg *eventsv1.OrderPaid) {
			msg.OccurredAt = &timestamppb.Timestamp{Seconds: 253402300800}
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := tt.payload
			if tt.mutate != nil {
				msg := validMessage()
				tt.mutate(msg)

				var err error
				payload, err = proto.Marshal(msg)
				require.NoError(t, err)
			}

			_, err := recordToOrderPaidEvent(kafka.Record{
				Message: kafka.Message{Value: payload},
			})

			require.Error(t, err)
		})
	}
}
