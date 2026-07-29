package health

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	postgrespool "github.com/horizoonn/factory-platform/platform/pkg/database/postgres/pool"
	"github.com/horizoonn/factory-platform/platform/pkg/logger"
)

type Checker struct {
	pool         postgrespool.Pool
	grpcConns    map[string]*grpc.ClientConn
	log          *logger.Logger
	checkTimeout time.Duration
}

func NewChecker(
	pool postgrespool.Pool,
	grpcConns map[string]*grpc.ClientConn,
	log *logger.Logger,
) *Checker {
	return &Checker{
		pool:         pool,
		grpcConns:    grpcConns,
		log:          log,
		checkTimeout: 3 * time.Second,
	}
}

func (c *Checker) Handler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), c.checkTimeout)
	defer cancel()

	checks := make(map[string]string)
	healthy := true

	if err := c.pool.Ping(ctx); err != nil {
		checks["database"] = "unavailable"
		c.log.Warn(ctx, "health check failed", zap.String("dependency", "database"), zap.Error(err))
		healthy = false
	} else {
		checks["database"] = "ok"
	}

	for name, conn := range c.grpcConns {
		if err := c.checkGRPC(ctx, conn); err != nil {
			checks[name] = "unavailable"
			c.log.Warn(ctx, "health check failed", zap.String("dependency", name), zap.Error(err))
			healthy = false
		} else {
			checks[name] = "ok"
		}
	}

	status := "healthy"
	statusCode := http.StatusOK
	if !healthy {
		status = "unhealthy"
		statusCode = http.StatusServiceUnavailable
	}

	body, err := json.Marshal(struct {
		Status       string            `json:"status"`
		Dependencies map[string]string `json:"dependencies"`
	}{
		Status:       status,
		Dependencies: checks,
	})
	if err != nil {
		c.log.Error(ctx, "encode health response", zap.Error(err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(statusCode)
	if _, err := w.Write(body); err != nil {
		c.log.Warn(ctx, "write health response", zap.Error(err))
	}
}

func (c *Checker) checkGRPC(ctx context.Context, conn *grpc.ClientConn) error {
	client := healthpb.NewHealthClient(conn)
	resp, err := client.Check(ctx, &healthpb.HealthCheckRequest{Service: ""})
	if err != nil {
		return err
	}
	if resp.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		return fmt.Errorf("grpc health status is %s", resp.GetStatus())
	}
	return nil
}
