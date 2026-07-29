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

	if err := envconfig.Process("ORDER_MIGRATIONS", &config); err != nil {
		return migrationsConfig{}, fmt.Errorf("process order migrations envconfig: %w", err)
	}
	if strings.TrimSpace(config.DirValue) == "" {
		return migrationsConfig{}, errors.New("order migrations directory is required")
	}

	return config, nil
}

func (c migrationsConfig) Dir() string {
	return c.DirValue
}
