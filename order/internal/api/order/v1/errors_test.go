package orderv1

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/horizoonn/factory-platform/order/internal/api/httpmiddleware"
	"github.com/horizoonn/factory-platform/order/internal/api/httpresponse"
	"github.com/horizoonn/factory-platform/order/internal/domain"
	"github.com/horizoonn/factory-platform/platform/pkg/logger"
	orderopenapi "github.com/horizoonn/factory-platform/shared/pkg/openapi/order/v1"
)

func TestHandler_NewError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		err        error
		statusCode int
		code       string
		message    string
	}{
		{
			name:       "not found",
			err:        domain.ErrNotFound,
			statusCode: http.StatusNotFound,
			code:       "ORDER_NOT_FOUND",
			message:    "Order not found",
		},
		{
			name:       "invalid request",
			err:        domain.ErrInvalidPaymentMethod,
			statusCode: http.StatusBadRequest,
			code:       "INVALID_PAYMENT_METHOD",
			message:    "Invalid payment method",
		},
		{
			name:       "conflict",
			err:        domain.ErrOrderAlreadyPaid,
			statusCode: http.StatusConflict,
			code:       "ORDER_ALREADY_PAID",
			message:    "Order is already paid",
		},
		{
			name:       "dependency unavailable",
			err:        domain.ErrDependencyUnavailable,
			statusCode: http.StatusServiceUnavailable,
			code:       "DEPENDENCY_UNAVAILABLE",
			message:    "Dependency service unavailable",
		},
		{
			name:       "dependency timeout",
			err:        domain.ErrDependencyTimeout,
			statusCode: http.StatusGatewayTimeout,
			code:       "DEPENDENCY_TIMEOUT",
			message:    "Dependency request timed out",
		},
		{
			name:       "invalid dependency response",
			err:        domain.ErrDependencyInvalidResponse,
			statusCode: http.StatusBadGateway,
			code:       "INVALID_DEPENDENCY_RESPONSE",
			message:    "Dependency returned an invalid response",
		},
		{
			name:       "request canceled",
			err:        context.Canceled,
			statusCode: statusClientClosedRequest,
			code:       "REQUEST_CANCELED",
			message:    "Request canceled",
		},
		{
			name:       "internal error is redacted",
			err:        errors.New("database password leaked"),
			statusCode: http.StatusInternalServerError,
			code:       "INTERNAL_SERVER_ERROR",
			message:    "Internal server error",
		},
	}

	handler := NewHandler(nil, logger.NewNop())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			response := handler.NewError(context.Background(), tt.err)

			assert.Equal(t, tt.statusCode, response.StatusCode)
			assert.Equal(t, tt.code, response.Response.Code)
			assert.Equal(t, tt.message, response.Response.Message)
			assert.False(t, response.Response.RequestID.IsSet())
		})
	}
}

func TestHandler_OgenErrorsUseCommonEnvelope(t *testing.T) {
	t.Parallel()

	handler := NewHandler(nil, logger.NewNop())
	orderServer, err := orderopenapi.NewServer(
		handler,
		orderopenapi.WithErrorHandler(handler.OgenErrorHandler),
		orderopenapi.WithNotFound(handler.NotFound),
		orderopenapi.WithMethodNotAllowed(handler.MethodNotAllowed),
	)
	require.NoError(t, err)

	server := httpmiddleware.Wrap(orderServer, logger.NewNop())

	tests := []struct {
		name       string
		method     string
		target     string
		body       string
		statusCode int
		code       string
	}{
		{
			name:       "malformed json",
			method:     http.MethodPost,
			target:     "/api/v1/orders",
			body:       "{",
			statusCode: http.StatusBadRequest,
			code:       "INVALID_REQUEST",
		},
		{
			name:       "route not found",
			method:     http.MethodGet,
			target:     "/api/v1/missing",
			statusCode: http.StatusNotFound,
			code:       "ROUTE_NOT_FOUND",
		},
		{
			name:       "method not allowed",
			method:     http.MethodDelete,
			target:     "/api/v1/orders",
			statusCode: http.StatusMethodNotAllowed,
			code:       "METHOD_NOT_ALLOWED",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			request := httptest.NewRequest(tt.method, tt.target, bytes.NewBufferString(tt.body))
			request.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()

			server.ServeHTTP(recorder, request)

			require.Equal(t, tt.statusCode, recorder.Code)
			assert.Equal(t, "application/json; charset=utf-8", recorder.Header().Get("Content-Type"))
			assert.NotEmpty(t, recorder.Header().Get("X-Request-ID"))

			var response httpresponse.Error
			require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
			assert.Equal(t, tt.code, response.Code)
			assert.NotEmpty(t, response.Message)
			assert.Equal(t, recorder.Header().Get("X-Request-ID"), response.RequestID)
		})
	}
}
