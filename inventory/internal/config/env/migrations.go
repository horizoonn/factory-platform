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

	if err := envconfig.Process("INVENTORY_MIGRATIONS", &config); err != nil {
		return migrationsConfig{}, fmt.Errorf("process inventory migrations envconfig: %w", err)
	}
	if strings.TrimSpace(config.DirValue) == "" {
		return migrationsConfig{}, errors.New("inventory migrations directory is required")
	}

	return config, nil
}

func (c migrationsConfig) Dir() string {
	return c.DirValue
}
