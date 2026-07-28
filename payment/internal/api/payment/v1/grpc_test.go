package paymentv1

import (
	"context"
	"net"
	"testing"
	"time"

	"buf.build/go/protovalidate"
	"github.com/google/uuid"
	protovalidatemiddleware "github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/protovalidate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	paymentmocks "github.com/horizoonn/factory-platform/payment/internal/api/payment/v1/mocks"
	"github.com/horizoonn/factory-platform/payment/internal/domain"
	servicedto "github.com/horizoonn/factory-platform/payment/internal/service/dto"
	"github.com/horizoonn/factory-platform/platform/pkg/logger"
	grpcmiddleware "github.com/horizoonn/factory-platform/platform/pkg/middleware/grpc"
	paymentpb "github.com/horizoonn/factory-platform/shared/pkg/proto/payment/v1"
)

func TestPaymentGRPC(t *testing.T) {
	orderID := uuid.MustParse("7d4a1f4f-07cc-48b2-b7c7-f6201f984001")
	userID := uuid.MustParse("7d4a1f4f-07cc-48b2-b7c7-f6201f984002")
	transactionID := uuid.MustParse("7d4a1f4f-07cc-48b2-b7c7-f6201f984003")

	tests := []struct {
		name          string
		request       *paymentpb.PayOrderRequest
		incomingID    string
		wantCode      codes.Code
		wantService   bool
		wantRequestID string
	}{
		{
			name: "valid request",
			request: &paymentpb.PayOrderRequest{
				OrderUuid:     orderID.String(),
				UserUuid:      userID.String(),
				PaymentMethod: paymentpb.PaymentMethod_PAYMENT_METHOD_CARD,
			},
			incomingID:    "request-123",
			wantCode:      codes.OK,
			wantService:   true,
			wantRequestID: "request-123",
		},
		{
			name: "protovalidate rejects invalid uuid",
			request: &paymentpb.PayOrderRequest{
				OrderUuid:     "invalid",
				UserUuid:      userID.String(),
				PaymentMethod: paymentpb.PaymentMethod_PAYMENT_METHOD_CARD,
			},
			wantCode: codes.InvalidArgument,
		},
		{
			name: "protovalidate rejects unspecified method",
			request: &paymentpb.PayOrderRequest{
				OrderUuid: orderID.String(),
				UserUuid:  userID.String(),
			},
			wantCode: codes.InvalidArgument,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := paymentmocks.NewPaymentService(t)
			if tt.wantService {
				service.EXPECT().
					PayOrder(mock.Anything, servicedto.PayOrderInput{
						OrderID:       orderID,
						UserID:        userID,
						PaymentMethod: domain.PaymentMethodCard,
					}).
					Return(servicedto.PayOrderResult{
						TransactionID: transactionID,
					}, nil).
					Once()
			}
			client := newBufconnClient(t, NewServer(service))

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if tt.incomingID != "" {
				ctx = metadata.NewOutgoingContext(
					ctx,
					metadata.Pairs(grpcmiddleware.RequestIDMetadataKey, tt.incomingID),
				)
			}

			var headers metadata.MD
			response, err := client.PayOrder(ctx, tt.request, grpc.Header(&headers))

			require.Equal(t, tt.wantCode, status.Code(err))
			requestIDs := headers.Get(grpcmiddleware.RequestIDMetadataKey)
			require.Len(t, requestIDs, 1)
			if tt.wantRequestID != "" {
				assert.Equal(t, tt.wantRequestID, requestIDs[0])
			} else {
				_, parseErr := uuid.Parse(requestIDs[0])
				require.NoError(t, parseErr)
			}
			if tt.wantCode == codes.OK {
				require.NotNil(t, response)
				assert.Equal(t, transactionID.String(), response.GetTransactionUuid())
			} else {
				assert.Nil(t, response)
			}
		})
	}
}

func newBufconnClient(
	t *testing.T,
	server paymentpb.PaymentServiceServer,
) paymentpb.PaymentServiceClient {
	t.Helper()

	validator, err := protovalidate.New()
	require.NoError(t, err)

	listener := bufconn.Listen(1024 * 1024)
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			grpcmiddleware.Logging(logger.NewNop()),
			protovalidatemiddleware.UnaryServerInterceptor(validator),
		),
	)
	paymentpb.RegisterPaymentServiceServer(grpcServer, server)

	go func() {
		_ = grpcServer.Serve(listener)
	}()
	t.Cleanup(func() {
		grpcServer.Stop()
		_ = listener.Close()
	})

	connection, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, connection.Close())
	})

	return paymentpb.NewPaymentServiceClient(connection)
}
