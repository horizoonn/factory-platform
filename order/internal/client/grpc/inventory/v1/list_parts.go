package inventoryv1

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/horizoonn/factory-platform/order/internal/client/converter"
	"github.com/horizoonn/factory-platform/order/internal/domain"
	inventorypb "github.com/horizoonn/factory-platform/shared/pkg/proto/inventory/v1"
)

func (c *Client) ListParts(
	ctx context.Context,
	partIDs []uuid.UUID,
) ([]domain.Part, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	ids := make([]string, 0, len(partIDs))
	for _, partID := range partIDs {
		ids = append(ids, partID.String())
	}

	resp, err := c.client.ListParts(ctx, &inventorypb.ListPartsRequest{
		Filter: &inventorypb.PartsFilter{
			Uuids: ids,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("list parts grpc call: %w", mapGRPCError(err))
	}

	parts := make([]domain.Part, 0, len(resp.GetParts()))
	for _, part := range resp.GetParts() {
		convertedPart, err := converter.PartFromProto(part)
		if err != nil {
			return nil, fmt.Errorf("convert part from proto: %w", err)
		}

		parts = append(parts, convertedPart)
	}

	return parts, nil
}

func mapGRPCError(err error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return context.Canceled
	case errors.Is(err, context.DeadlineExceeded):
		return domain.ErrDependencyTimeout
	}

	switch status.Code(err) {
	case codes.Canceled:
		return context.Canceled
	case codes.DeadlineExceeded:
		return domain.ErrDependencyTimeout
	case codes.InvalidArgument:
		return errors.Join(domain.ErrDependencyInvalidResponse, err)
	case codes.NotFound:
		return domain.ErrPartsNotFound
	case codes.Unavailable:
		return domain.ErrDependencyUnavailable
	default:
		return err
	}
}
