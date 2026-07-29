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

func TestServer_ListParts(t *testing.T) {
	partID := uuid.MustParse("7d4a1f4f-07cc-48b2-b7c7-f6201f982101")
	filter := domain.PartsFilter{
		UUIDs:      []uuid.UUID{partID},
		Names:      []string{"warp engine"},
		Categories: []domain.Category{domain.CategoryEngine},
		Tags:       []string{"critical"},
	}
	parts := []domain.Part{{
		ID:            partID,
		Name:          "warp engine",
		Description:   "primary engine",
		Price:         1250.50,
		StockQuantity: 7,
		Category:      domain.CategoryEngine,
		CreatedAt:     time.Date(2026, time.July, 28, 12, 0, 0, 0, time.UTC),
		UpdatedAt:     time.Date(2026, time.July, 28, 13, 0, 0, 0, time.UTC),
	}}
	serviceErr := errors.New("postgres unavailable")

	validRequest := func() *inventorypb.ListPartsRequest {
		return &inventorypb.ListPartsRequest{
			Filter: &inventorypb.PartsFilter{
				Uuids:      []string{partID.String()},
				Names:      []string{"warp engine"},
				Categories: []inventorypb.Category{inventorypb.Category_CATEGORY_ENGINE},
				Tags:       []string{"critical"},
			},
		}
	}

	tests := []struct {
		name        string
		request     *inventorypb.ListPartsRequest
		serviceErr  error
		wantCode    codes.Code
		wantService bool
	}{
		{name: "success", request: validRequest(), wantCode: codes.OK, wantService: true},
		{name: "empty filter", request: &inventorypb.ListPartsRequest{}, wantCode: codes.OK, wantService: true},
		{
			name: "invalid uuid",
			request: &inventorypb.ListPartsRequest{Filter: &inventorypb.PartsFilter{
				Uuids: []string{"invalid"},
			}},
			wantCode: codes.InvalidArgument,
		},
		{
			name: "nil uuid",
			request: &inventorypb.ListPartsRequest{Filter: &inventorypb.PartsFilter{
				Uuids: []string{uuid.Nil.String()},
			}},
			wantCode: codes.InvalidArgument,
		},
		{
			name: "unknown category",
			request: &inventorypb.ListPartsRequest{Filter: &inventorypb.PartsFilter{
				Categories: []inventorypb.Category{inventorypb.Category(999)},
			}},
			wantCode: codes.InvalidArgument,
		},
		{name: "context canceled", request: validRequest(), serviceErr: context.Canceled, wantCode: codes.Canceled, wantService: true},
		{name: "deadline exceeded", request: validRequest(), serviceErr: context.DeadlineExceeded, wantCode: codes.DeadlineExceeded, wantService: true},
		{name: "internal error", request: validRequest(), serviceErr: serviceErr, wantCode: codes.Internal, wantService: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := inventorymocks.NewInventoryService(t)
			if tt.wantService {
				expectedFilter := filter
				serviceResult := parts
				if tt.request.GetFilter() == nil {
					expectedFilter = domain.PartsFilter{}
					serviceResult = []domain.Part{}
				}
				if tt.serviceErr != nil {
					serviceResult = nil
				}
				service.EXPECT().
					ListParts(mock.Anything, expectedFilter).
					Return(serviceResult, tt.serviceErr).
					Once()
			}
			server := NewServer(service)

			response, err := server.ListParts(context.Background(), tt.request)

			require.Equal(t, tt.wantCode, status.Code(err))
			if tt.wantCode == codes.OK {
				require.NotNil(t, response)
				if tt.request.GetFilter() == nil {
					assert.Empty(t, response.GetParts())
				} else {
					require.Len(t, response.GetParts(), 1)
					assert.Equal(t, partID.String(), response.GetParts()[0].GetUuid())
				}
			} else {
				assert.Nil(t, response)
			}
		})
	}
}
