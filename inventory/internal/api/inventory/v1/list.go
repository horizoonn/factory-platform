package inventoryv1

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/horizoonn/factory-platform/inventory/internal/converter"
	inventorypb "github.com/horizoonn/factory-platform/shared/pkg/proto/inventory/v1"
)

func (s *Server) ListParts(
	ctx context.Context,
	req *inventorypb.ListPartsRequest,
) (*inventorypb.ListPartsResponse, error) {
	filter, err := converter.FilterToDomain(req.GetFilter())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	parts, err := s.service.ListParts(ctx, filter)
	if err != nil {
		switch {
		case errors.Is(err, context.Canceled):
			return nil, status.Error(codes.Canceled, "request canceled")
		case errors.Is(err, context.DeadlineExceeded):
			return nil, status.Error(codes.DeadlineExceeded, "request deadline exceeded")
		default:
			return nil, status.Error(codes.Internal, "internal error")
		}
	}

	return &inventorypb.ListPartsResponse{
		Parts: converter.PartsToProto(parts),
	}, nil
}
