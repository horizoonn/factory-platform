package app

import (
	"context"

	"github.com/google/uuid"

	paymentapi "github.com/horizoonn/factory-platform/payment/internal/api/payment/v1"
	"github.com/horizoonn/factory-platform/payment/internal/config"
	paymentrepo "github.com/horizoonn/factory-platform/payment/internal/repository/payment"
	paymentservice "github.com/horizoonn/factory-platform/payment/internal/service/payment"
	pgxpool "github.com/horizoonn/factory-platform/platform/pkg/database/postgres/pool/pgx"
	paymentpb "github.com/horizoonn/factory-platform/shared/pkg/proto/payment/v1"
)

type diContainer struct {
	cfg config.Config

	paymentV1API paymentpb.PaymentServiceServer

	paymentService paymentapi.PaymentService
	paymentRepo    paymentservice.Repository

	postgresPool *pgxpool.Pool
}

func newDIContainer(cfg config.Config) *diContainer {
	return &diContainer{
		cfg: cfg,
	}
}

func (d *diContainer) PaymentV1API() paymentpb.PaymentServiceServer {
	if d.paymentV1API == nil {
		d.paymentV1API = paymentapi.NewServer(d.PaymentService())
	}

	return d.paymentV1API
}

func (d *diContainer) PaymentService() paymentapi.PaymentService {
	if d.paymentService == nil {
		d.paymentService = paymentservice.NewService(
			d.PaymentRepository(),
			uuid.NewRandom,
		)
	}

	return d.paymentService
}

func (d *diContainer) PaymentRepository() paymentservice.Repository {
	if d.paymentRepo == nil {
		if d.postgresPool == nil {
			panic("postgres pool is not initialized")
		}
		d.paymentRepo = paymentrepo.NewRepository(d.postgresPool)
	}

	return d.paymentRepo
}

func (d *diContainer) InitPostgresPool(ctx context.Context) error {
	if d.postgresPool == nil {
		postgresPool, err := pgxpool.NewPool(ctx, d.cfg.Postgres())
		if err != nil {
			return err
		}

		d.postgresPool = postgresPool
	}

	return nil
}

func (d *diContainer) PostgresPool() *pgxpool.Pool {
	return d.postgresPool
}

func (d *diContainer) Close(_ context.Context) {
	if d.postgresPool != nil {
		d.postgresPool.Close()
		d.postgresPool = nil
	}
}
