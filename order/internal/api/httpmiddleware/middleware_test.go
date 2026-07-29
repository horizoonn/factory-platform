package httpmiddleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/horizoonn/factory-platform/order/internal/api/httpresponse"
	"github.com/horizoonn/factory-platform/platform/pkg/logger"
)

func TestWrap_RequestID(t *testing.T) {
	t.Parallel()

	requestID := uuid.NewString()
	handler := Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, requestID, RequestID(r.Context()))
		w.WriteHeader(http.StatusNoContent)
	}), logger.NewNop())

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set(requestIDHeader, requestID)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusNoContent, recorder.Code)
	assert.Equal(t, requestID, recorder.Header().Get(requestIDHeader))
}

func TestWrap_ReplacesInvalidRequestID(t *testing.T) {
	t.Parallel()

	handler := Wrap(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), logger.NewNop())

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set(requestIDHeader, "invalid")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	generatedID := recorder.Header().Get(requestIDHeader)
	parsedID, err := uuid.Parse(generatedID)
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, parsedID)
}

func TestWrap_RecoversPanic(t *testing.T) {
	t.Parallel()

	handler := Wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	}), logger.NewNop())

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusInternalServerError, recorder.Code)
	assert.Equal(t, "application/json; charset=utf-8", recorder.Header().Get("Content-Type"))

	var response httpresponse.Error
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	assert.Equal(t, "INTERNAL_SERVER_ERROR", response.Code)
	assert.Equal(t, "Internal server error", response.Message)
	assert.Equal(t, recorder.Header().Get(requestIDHeader), response.RequestID)
}
