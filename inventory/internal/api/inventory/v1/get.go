package inventoryv1

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/horizoonn/factory-platform/inventory/internal/converter"
	"github.com/horizoonn/factory-platform/inventory/internal/domain"
	inventorypb "github.com/horizoonn/factory-platform/shared/pkg/proto/inventory/v1"
)

func (s *Server) GetPart(
	ctx context.Context,
	req *inventorypb.GetPartRequest,
) (*inventorypb.GetPartResponse, error) {
	id, err := uuid.Parse(req.GetUuid())
	if err != nil || id == uuid.Nil {
		return nil, status.Error(codes.InvalidArgument, "invalid part uuid")
	}

	part, err := s.service.GetPart(ctx, id)
	if err != nil {
		switch {
		case errors.Is(err, context.Canceled):
			return nil, status.Error(codes.Canceled, "request canceled")
		case errors.Is(err, context.DeadlineExceeded):
			return nil, status.Error(codes.DeadlineExceeded, "request deadline exceeded")
		case errors.Is(err, domain.ErrPartIDRequired):
			return nil, status.Error(codes.InvalidArgument, "part id is required")
		case errors.Is(err, domain.ErrNotFound):
			return nil, status.Errorf(codes.NotFound, "part with id=%q not found", id)
		default:
			return nil, status.Error(codes.Internal, "internal error")
		}
	}

	return &inventorypb.GetPartResponse{
		Part: converter.PartToProto(&part),
	}, nil
}
