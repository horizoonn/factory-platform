package env

import (
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type inventoryGRPCConfig struct {
	Host         string        `envconfig:"HOST" required:"true"`
	Port         string        `envconfig:"PORT" required:"true"`
	TimeoutValue time.Duration `envconfig:"TIMEOUT" default:"5s"`
}

func NewInventoryGRPCConfig() (inventoryGRPCConfig, error) {
	var config inventoryGRPCConfig

	if err := envconfig.Process("INVENTORY_GRPC", &config); err != nil {
		return inventoryGRPCConfig{}, fmt.Errorf("process inventory grpc envconfig: %w", err)
	}
	if err := validateAddress(config.Host, config.Port); err != nil {
		return inventoryGRPCConfig{}, fmt.Errorf("validate inventory grpc address: %w", err)
	}
	if config.TimeoutValue <= 0 {
		return inventoryGRPCConfig{}, errors.New("inventory grpc timeout must be positive")
	}

	return config, nil
}

func (c inventoryGRPCConfig) Address() string {
	return net.JoinHostPort(c.Host, c.Port)
}

func (c inventoryGRPCConfig) Timeout() time.Duration {
	return c.TimeoutValue
}
