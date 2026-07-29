package paymentv1

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/horizoonn/factory-platform/order/internal/domain"
)

func TestMapGRPCError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want error
	}{
		{name: "canceled", err: status.Error(codes.Canceled, "canceled"), want: context.Canceled},
		{name: "deadline", err: status.Error(codes.DeadlineExceeded, "timeout"), want: domain.ErrDependencyTimeout},
		{name: "invalid argument", err: status.Error(codes.InvalidArgument, "invalid"), want: domain.ErrDependencyInvalidResponse},
		{name: "already exists", err: status.Error(codes.AlreadyExists, "exists"), want: domain.ErrDependencyConflict},
		{name: "failed precondition", err: status.Error(codes.FailedPrecondition, "conflict"), want: domain.ErrDependencyConflict},
		{name: "unavailable", err: status.Error(codes.Unavailable, "unavailable"), want: domain.ErrDependencyUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			require.ErrorIs(t, mapGRPCError(tt.err), tt.want)
		})
	}

	unknown := errors.New("unknown")
	require.ErrorIs(t, mapGRPCError(unknown), unknown)
}
