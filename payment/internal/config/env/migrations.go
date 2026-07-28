package env

import (
	"errors"
	"fmt"
	"strings"

	"github.com/kelseyhightower/envconfig"
)

type migrationsConfig struct {
	DirValue string `envconfig:"DIR" required:"true"`
}

func NewMigrationsConfig() (migrationsConfig, error) {
	var config migrationsConfig

	if err := envconfig.Process("PAYMENT_MIGRATIONS", &config); err != nil {
		return migrationsConfig{}, fmt.Errorf(
			"process payment migrations envconfig: %w",
			err,
		)
	}
	if strings.TrimSpace(config.DirValue) == "" {
		return migrationsConfig{}, errors.New(
			"payment migrations directory is required",
		)
	}

	return config, nil
}

func (c migrationsConfig) Dir() string {
	return c.DirValue
}
