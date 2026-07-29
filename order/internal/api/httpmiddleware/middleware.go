package httpmiddleware

import (
	"context"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/horizoonn/factory-platform/order/internal/api/httpresponse"
	"github.com/horizoonn/factory-platform/platform/pkg/logger"
)

const requestIDHeader = "X-Request-ID"

type requestIDContextKey struct{}

func Wrap(next http.Handler, log *logger.Logger) http.Handler {
	return requestID(
		accessLogging(
			recovery(next, log),
			log,
		),
	)
}

func RequestID(ctx context.Context) string {
	requestID, _ := ctx.Value(requestIDContextKey{}).(string)
	return requestID
}

func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(requestIDHeader)
		parsedID, err := uuid.Parse(id)
		if err != nil || parsedID == uuid.Nil {
			id = uuid.NewString()
		}

		ctx := context.WithValue(r.Context(), requestIDContextKey{}, id)
		ctx = logger.WithRequestID(ctx, id)
		w.Header().Set(requestIDHeader, id)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func recovery(next http.Handler, log *logger.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		defer func(ctx context.Context) {
			if recovered := recover(); recovered != nil {
				log.Error(
					ctx,
					"panic recovered from http request",
					zap.Any("panic", recovered),
					zap.ByteString("stack", debug.Stack()),
				)
				if state, ok := w.(interface{ responseWritten() bool }); ok &&
					state.responseWritten() {
					return
				}
				httpresponse.Write(
					w,
					http.StatusInternalServerError,
					"INTERNAL_SERVER_ERROR",
					"Internal server error",
					RequestID(ctx),
				)
			}
		}(ctx)

		next.ServeHTTP(w, r)
	})
}

func accessLogging(next http.Handler, log *logger.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startedAt := time.Now()
		recorder := &responseRecorder{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		next.ServeHTTP(recorder, r)

		fields := []zap.Field{
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.Int("status_code", recorder.statusCode),
			zap.Int("response_bytes", recorder.bytesWritten),
			zap.Duration("duration", time.Since(startedAt)),
		}
		switch {
		case recorder.statusCode >= http.StatusInternalServerError:
			log.Error(r.Context(), "http request completed", fields...)
		case recorder.statusCode >= http.StatusBadRequest:
			log.Warn(r.Context(), "http request completed", fields...)
		default:
			log.Info(r.Context(), "http request completed", fields...)
		}
	})
}

type responseRecorder struct {
	http.ResponseWriter
	statusCode   int
	bytesWritten int
	wroteHeader  bool
}

func (r *responseRecorder) WriteHeader(statusCode int) {
	if r.wroteHeader {
		return
	}

	r.statusCode = statusCode
	r.wroteHeader = true
	r.ResponseWriter.WriteHeader(statusCode)
}

func (r *responseRecorder) Write(body []byte) (int, error) {
	if !r.wroteHeader {
		r.WriteHeader(http.StatusOK)
	}

	written, err := r.ResponseWriter.Write(body)
	r.bytesWritten += written
	return written, err
}

func (r *responseRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

func (r *responseRecorder) responseWritten() bool {
	return r.wroteHeader
}
