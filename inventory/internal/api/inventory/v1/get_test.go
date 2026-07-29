package inventoryv1

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	inventorymocks "github.com/horizoonn/factory-platform/inventory/internal/api/inventory/v1/mocks"
	"github.com/horizoonn/factory-platform/inventory/internal/domain"
	inventorypb "github.com/horizoonn/factory-platform/shared/pkg/proto/inventory/v1"
)

func TestServer_GetPart(t *testing.T) {
	partID := uuid.MustParse("7d4a1f4f-07cc-48b2-b7c7-f6201f982001")
	serviceErr := errors.New("postgres unavailable")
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
		name        string
		request     *inventorypb.GetPartRequest
		serviceErr  error
		wantCode    codes.Code
		wantService bool
	}{
		{
			name:        "success",
			request:     &inventorypb.GetPartRequest{Uuid: partID.String()},
			wantCode:    codes.OK,
			wantService: true,
		},
		{
			name:     "invalid uuid",
			request:  &inventorypb.GetPartRequest{Uuid: "invalid"},
			wantCode: codes.InvalidArgument,
		},
		{
			name:     "nil uuid",
			request:  &inventorypb.GetPartRequest{Uuid: uuid.Nil.String()},
			wantCode: codes.InvalidArgument,
		},
		{
			name:        "service validation error",
			request:     &inventorypb.GetPartRequest{Uuid: partID.String()},
			serviceErr:  domain.ErrPartIDRequired,
			wantCode:    codes.InvalidArgument,
			wantService: true,
		},
		{
			name:        "part not found",
			request:     &inventorypb.GetPartRequest{Uuid: partID.String()},
			serviceErr:  domain.ErrNotFound,
			wantCode:    codes.NotFound,
			wantService: true,
		},
		{
			name:        "context canceled",
			request:     &inventorypb.GetPartRequest{Uuid: partID.String()},
			serviceErr:  context.Canceled,
			wantCode:    codes.Canceled,
			wantService: true,
		},
		{
			name:        "deadline exceeded",
			request:     &inventorypb.GetPartRequest{Uuid: partID.String()},
			serviceErr:  context.DeadlineExceeded,
			wantCode:    codes.DeadlineExceeded,
			wantService: true,
		},
		{
			name:        "internal error",
			request:     &inventorypb.GetPartRequest{Uuid: partID.String()},
			serviceErr:  serviceErr,
			wantCode:    codes.Internal,
			wantService: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := inventorymocks.NewInventoryService(t)
			if tt.wantService {
				serviceResult := part
				if tt.serviceErr != nil {
					serviceResult = domain.Part{}
				}
				service.EXPECT().
					GetPart(mock.Anything, partID).
					Return(serviceResult, tt.serviceErr).
					Once()
			}
			server := NewServer(service)

			response, err := server.GetPart(context.Background(), tt.request)

			require.Equal(t, tt.wantCode, status.Code(err))
			if tt.wantCode == codes.OK {
				require.NotNil(t, response)
				require.NotNil(t, response.GetPart())
				assert.Equal(t, partID.String(), response.GetPart().GetUuid())
				assert.Equal(t, part.Name, response.GetPart().GetName())
			} else {
				assert.Nil(t, response)
			}
		})
	}
}
