package grpc

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/horizoonn/factory-platform/platform/pkg/logger"
)

const RequestIDMetadataKey = "x-request-id"

type Logger interface {
	Debug(ctx context.Context, msg string, fields ...zap.Field)
	Info(ctx context.Context, msg string, fields ...zap.Field)
	Warn(ctx context.Context, msg string, fields ...zap.Field)
	Error(ctx context.Context, msg string, fields ...zap.Field)
}

func Logging(log Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		requestID := requestIDFromContext(ctx)
		ctx = logger.WithRequestID(ctx, requestID)

		if err := grpc.SetHeader(
			ctx,
			metadata.Pairs(RequestIDMetadataKey, requestID),
		); err != nil {
			log.Warn(
				ctx,
				"failed to set grpc request id header",
				zap.Error(err),
			)
		}

		startedAt := time.Now()
		log.Debug(
			ctx,
			"incoming grpc request",
			zap.String("grpc_method", info.FullMethod),
		)

		response, err := handler(ctx, req)
		logResult(
			ctx,
			log,
			info.FullMethod,
			status.Code(err),
			time.Since(startedAt),
			err,
		)

		return response, err
	}
}

func requestIDFromContext(ctx context.Context) string {
	requestIDs := metadata.ValueFromIncomingContext(
		ctx,
		RequestIDMetadataKey,
	)
	if len(requestIDs) == 1 {
		requestID := strings.TrimSpace(requestIDs[0])
		if requestID != "" {
			return requestID
		}
	}

	return uuid.NewString()
}

func logResult(
	ctx context.Context,
	log Logger,
	method string,
	code codes.Code,
	duration time.Duration,
	err error,
) {
	fields := []zap.Field{
		zap.String("grpc_method", method),
		zap.String("grpc_code", code.String()),
		zap.Duration("duration", duration),
	}

	switch code {
	case codes.OK:
		log.Info(ctx, "grpc request handled", fields...)
	case codes.Internal, codes.Unknown, codes.DataLoss:
		log.Error(
			ctx,
			"grpc request failed",
			append(fields, zap.Error(err))...,
		)
	default:
		log.Warn(
			ctx,
			"grpc request rejected",
			append(fields, zap.Error(err))...,
		)
	}
}
