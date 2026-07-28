package config

import (
	"time"

	pgxpool "github.com/horizoonn/factory-platform/platform/pkg/database/postgres/pool/pgx"
	"github.com/horizoonn/factory-platform/platform/pkg/logger"
)

type Config interface {
	PaymentGRPC() PaymentGRPCConfig
	Migrations() MigrationsConfig
	App() AppConfig
	Logger() logger.Config
	Postgres() pgxpool.Config
}

type PaymentGRPCConfig interface {
	Address() string
}

type MigrationsConfig interface {
	Dir() string
}

type AppConfig interface {
	ShutdownTimeout() time.Duration
}
