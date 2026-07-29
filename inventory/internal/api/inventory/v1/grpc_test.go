package inventoryv1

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

	inventorymocks "github.com/horizoonn/factory-platform/inventory/internal/api/inventory/v1/mocks"
	"github.com/horizoonn/factory-platform/inventory/internal/domain"
	"github.com/horizoonn/factory-platform/platform/pkg/logger"
	grpcmiddleware "github.com/horizoonn/factory-platform/platform/pkg/middleware/grpc"
	inventorypb "github.com/horizoonn/factory-platform/shared/pkg/proto/inventory/v1"
)

func TestInventoryGRPC(t *testing.T) {
	partID := uuid.MustParse("7d4a1f4f-07cc-48b2-b7c7-f6201f982201")
	part := domain.Part{
		ID:            partID,
		Name:          "warp engine",
		Description:   "primary engine",
		Price:         1250.50,
		StockQuantity: 7,
		Category:      domain.CategoryEngine,
		CreatedAt:     time.Date(2026, time.July, 28, 12, 0, 0, 0, time.UTC),
		UpdatedAt:     time.Date(2026, time.July, 28, 13, 0, 0, 0, time.UTC),
	}

	tests := []struct {
		name          string
		request       *inventorypb.GetPartRequest
		incomingID    string
		wantCode      codes.Code
		wantService   bool
		wantRequestID string
	}{
		{
			name:          "valid request",
			request:       &inventorypb.GetPartRequest{Uuid: partID.String()},
			incomingID:    "request-123",
			wantCode:      codes.OK,
			wantService:   true,
			wantRequestID: "request-123",
		},
		{
			name:     "protovalidate rejects invalid uuid",
			request:  &inventorypb.GetPartRequest{Uuid: "invalid"},
			wantCode: codes.InvalidArgument,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := inventorymocks.NewInventoryService(t)
			if tt.wantService {
				service.EXPECT().
					GetPart(mock.Anything, partID).
					Return(part, nil).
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
			response, err := client.GetPart(ctx, tt.request, grpc.Header(&headers))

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
				require.NotNil(t, response.GetPart())
				assert.Equal(t, partID.String(), response.GetPart().GetUuid())
			} else {
				assert.Nil(t, response)
			}
		})
	}
}

func TestInventoryGRPC_ListParts(t *testing.T) {
	partID := uuid.MustParse("7d4a1f4f-07cc-48b2-b7c7-f6201f982202")

	tests := []struct {
		name        string
		request     *inventorypb.ListPartsRequest
		wantCode    codes.Code
		wantService bool
	}{
		{
			name: "valid request",
			request: &inventorypb.ListPartsRequest{
				Filter: &inventorypb.PartsFilter{
					Uuids:      []string{partID.String()},
					Categories: []inventorypb.Category{inventorypb.Category_CATEGORY_ENGINE},
				},
			},
			wantCode:    codes.OK,
			wantService: true,
		},
		{
			name: "protovalidate rejects unknown category",
			request: &inventorypb.ListPartsRequest{
				Filter: &inventorypb.PartsFilter{
					Categories: []inventorypb.Category{inventorypb.Category(999)},
				},
			},
			wantCode: codes.InvalidArgument,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := inventorymocks.NewInventoryService(t)
			if tt.wantService {
				service.EXPECT().
					ListParts(mock.Anything, domain.PartsFilter{
						UUIDs:      []uuid.UUID{partID},
						Categories: []domain.Category{domain.CategoryEngine},
					}).
					Return([]domain.Part{}, nil).
					Once()
			}
			client := newBufconnClient(t, NewServer(service))

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			var headers metadata.MD
			response, err := client.ListParts(ctx, tt.request, grpc.Header(&headers))

			require.Equal(t, tt.wantCode, status.Code(err))
			requestIDs := headers.Get(grpcmiddleware.RequestIDMetadataKey)
			require.Len(t, requestIDs, 1)
			_, parseErr := uuid.Parse(requestIDs[0])
			require.NoError(t, parseErr)
			if tt.wantCode == codes.OK {
				require.NotNil(t, response)
				assert.Empty(t, response.GetParts())
			} else {
				assert.Nil(t, response)
			}
		})
	}
}

func newBufconnClient(
	t *testing.T,
	server inventorypb.InventoryServiceServer,
) inventorypb.InventoryServiceClient {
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
	inventorypb.RegisterInventoryServiceServer(grpcServer, server)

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

	return inventorypb.NewInventoryServiceClient(connection)
}
