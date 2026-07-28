package config

import (
	"fmt"

	"github.com/horizoonn/factory-platform/payment/internal/config/env"
	pgxpool "github.com/horizoonn/factory-platform/platform/pkg/database/postgres/pool/pgx"
	"github.com/horizoonn/factory-platform/platform/pkg/logger"
)

type envConfig struct {
	paymentGRPC PaymentGRPCConfig
	migrations  MigrationsConfig
	app         AppConfig
	logger      logger.Config
	postgres    pgxpool.Config
}

func NewConfig() (Config, error) {
	paymentGRPCConfig, err := env.NewPaymentGRPCConfig()
	if err != nil {
		return nil, fmt.Errorf("get payment grpc config: %w", err)
	}

	migrationsConfig, err := env.NewMigrationsConfig()
	if err != nil {
		return nil, fmt.Errorf("get migrations config: %w", err)
	}

	appConfig, err := env.NewAppConfig()
	if err != nil {
		return nil, fmt.Errorf("get app config: %w", err)
	}

	loggerConfig, err := logger.NewConfigFromEnv("payment")
	if err != nil {
		return nil, fmt.Errorf("get logger config: %w", err)
	}

	postgresConfig, err := pgxpool.NewConfig()
	if err != nil {
		return nil, fmt.Errorf("get postgres config: %w", err)
	}

	return envConfig{
		paymentGRPC: paymentGRPCConfig,
		migrations:  migrationsConfig,
		app:         appConfig,
		logger:      loggerConfig,
		postgres:    postgresConfig,
	}, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		err = fmt.Errorf("get payment config: %w", err)
		panic(err)
	}

	return config
}

func (c envConfig) PaymentGRPC() PaymentGRPCConfig {
	return c.paymentGRPC
}

func (c envConfig) Migrations() MigrationsConfig {
	return c.migrations
}

func (c envConfig) App() AppConfig {
	return c.app
}

func (c envConfig) Logger() logger.Config {
	return c.logger
}

func (c envConfig) Postgres() pgxpool.Config {
	return c.postgres
}
