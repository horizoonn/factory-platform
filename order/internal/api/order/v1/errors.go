package orderv1

import (
	"context"
	"errors"
	"net/http"

	"github.com/ogen-go/ogen/ogenerrors"
	"go.uber.org/zap"

	"github.com/horizoonn/factory-platform/order/internal/api/httpmiddleware"
	"github.com/horizoonn/factory-platform/order/internal/api/httpresponse"
	"github.com/horizoonn/factory-platform/order/internal/domain"
	orderopenapi "github.com/horizoonn/factory-platform/shared/pkg/openapi/order/v1"
)

type errorDescriptor struct {
	statusCode int
	code       string
	message    string
}

const statusClientClosedRequest = 499

func (h *Handler) NewError(
	ctx context.Context,
	err error,
) *orderopenapi.ErrorResponseStatusCode {
	descriptor := describeError(err)
	h.logError(ctx, descriptor, err)

	response := orderopenapi.ErrorResponse{
		Code:    descriptor.code,
		Message: descriptor.message,
	}
	if requestID := httpmiddleware.RequestID(ctx); requestID != "" {
		response.RequestID = orderopenapi.NewOptString(requestID)
	}

	return &orderopenapi.ErrorResponseStatusCode{
		StatusCode: descriptor.statusCode,
		Response:   response,
	}
}

func (h *Handler) OgenErrorHandler(
	ctx context.Context,
	w http.ResponseWriter,
	_ *http.Request,
	err error,
) {
	descriptor := describeOgenError(err)
	h.logError(ctx, descriptor, err)
	httpresponse.Write(
		w,
		descriptor.statusCode,
		descriptor.code,
		descriptor.message,
		httpmiddleware.RequestID(ctx),
	)
}

func (h *Handler) NotFound(w http.ResponseWriter, r *http.Request) {
	descriptor := errorDescriptor{
		statusCode: http.StatusNotFound,
		code:       "ROUTE_NOT_FOUND",
		message:    "Route not found",
	}
	httpresponse.Write(
		w,
		descriptor.statusCode,
		descriptor.code,
		descriptor.message,
		httpmiddleware.RequestID(r.Context()),
	)
}

func (h *Handler) MethodNotAllowed(
	w http.ResponseWriter,
	r *http.Request,
	allowed string,
) {
	w.Header().Set("Allow", allowed)
	descriptor := errorDescriptor{
		statusCode: http.StatusMethodNotAllowed,
		code:       "METHOD_NOT_ALLOWED",
		message:    "Method not allowed",
	}
	httpresponse.Write(
		w,
		descriptor.statusCode,
		descriptor.code,
		descriptor.message,
		httpmiddleware.RequestID(r.Context()),
	)
}

func (h *Handler) logError(
	ctx context.Context,
	descriptor errorDescriptor,
	err error,
) {
	if err == nil {
		return
	}

	fields := []zap.Field{
		zap.Int("status_code", descriptor.statusCode),
		zap.String("error_code", descriptor.code),
		zap.Error(err),
	}

	switch {
	case errors.Is(err, context.Canceled):
		h.log.Debug(ctx, "http request canceled", fields...)
	case descriptor.statusCode >= http.StatusInternalServerError:
		h.log.Error(ctx, "http request failed", fields...)
	}
}

func describeError(err error) errorDescriptor {
	switch {
	case errors.Is(err, context.Canceled):
		return errorDescriptor{
			statusCode: statusClientClosedRequest,
			code:       "REQUEST_CANCELED",
			message:    "Request canceled",
		}
	case errors.Is(err, context.DeadlineExceeded),
		errors.Is(err, domain.ErrDependencyTimeout):
		return errorDescriptor{
			statusCode: http.StatusGatewayTimeout,
			code:       "DEPENDENCY_TIMEOUT",
			message:    "Dependency request timed out",
		}
	case errors.Is(err, domain.ErrDependencyUnavailable):
		return errorDescriptor{
			statusCode: http.StatusServiceUnavailable,
			code:       "DEPENDENCY_UNAVAILABLE",
			message:    "Dependency service unavailable",
		}
	case errors.Is(err, domain.ErrNotFound):
		return errorDescriptor{
			statusCode: http.StatusNotFound,
			code:       "ORDER_NOT_FOUND",
			message:    "Order not found",
		}
	case errors.Is(err, domain.ErrUserIDRequired):
		return badRequestDescriptor("USER_ID_REQUIRED", "User id is required")
	case errors.Is(err, domain.ErrEmptyParts):
		return badRequestDescriptor("PARTS_REQUIRED", "Parts list is empty")
	case errors.Is(err, domain.ErrPartsNotFound):
		return badRequestDescriptor("PARTS_NOT_FOUND", "Some parts were not found")
	case errors.Is(err, domain.ErrInvalidPaymentMethod):
		return badRequestDescriptor("INVALID_PAYMENT_METHOD", "Invalid payment method")
	case errors.Is(err, domain.ErrOrderIDRequired):
		return badRequestDescriptor("ORDER_ID_REQUIRED", "Order id is required")
	case errors.Is(err, domain.ErrDependencyInvalidResponse):
		return errorDescriptor{
			statusCode: http.StatusBadGateway,
			code:       "INVALID_DEPENDENCY_RESPONSE",
			message:    "Dependency returned an invalid response",
		}
	case errors.Is(err, domain.ErrOrderAlreadyPaid):
		return conflictDescriptor("ORDER_ALREADY_PAID", "Order is already paid")
	case errors.Is(err, domain.ErrOrderCancelled):
		return conflictDescriptor("ORDER_CANCELLED", "Order is canceled")
	case errors.Is(err, domain.ErrInvalidOrderStatus):
		return conflictDescriptor("INVALID_ORDER_STATUS", "Order cannot be changed in current status")
	case errors.Is(err, domain.ErrDependencyConflict):
		return conflictDescriptor("PAYMENT_CONFLICT", "Payment conflict")
	case errors.Is(err, domain.ErrNotImplemented):
		return errorDescriptor{
			statusCode: http.StatusNotImplemented,
			code:       "NOT_IMPLEMENTED",
			message:    "Not implemented",
		}
	default:
		return errorDescriptor{
			statusCode: http.StatusInternalServerError,
			code:       "INTERNAL_SERVER_ERROR",
			message:    "Internal server error",
		}
	}
}

func describeOgenError(err error) errorDescriptor {
	statusCode := ogenerrors.ErrorCode(err)
	switch statusCode {
	case http.StatusBadRequest:
		return badRequestDescriptor("INVALID_REQUEST", "Invalid request")
	case http.StatusUnsupportedMediaType:
		return errorDescriptor{
			statusCode: statusCode,
			code:       "UNSUPPORTED_MEDIA_TYPE",
			message:    "Unsupported media type",
		}
	case http.StatusNotImplemented:
		return errorDescriptor{
			statusCode: statusCode,
			code:       "NOT_IMPLEMENTED",
			message:    "Not implemented",
		}
	default:
		return errorDescriptor{
			statusCode: http.StatusInternalServerError,
			code:       "INTERNAL_SERVER_ERROR",
			message:    "Internal server error",
		}
	}
}

func badRequestDescriptor(code, message string) errorDescriptor {
	return errorDescriptor{
		statusCode: http.StatusBadRequest,
		code:       code,
		message:    message,
	}
}

func conflictDescriptor(code, message string) errorDescriptor {
	return errorDescriptor{
		statusCode: http.StatusConflict,
		code:       code,
		message:    message,
	}
}
