package env

import (
	"fmt"
	"net"

	"github.com/kelseyhightower/envconfig"
)

type inventoryHTTPConfig struct {
	Host string `envconfig:"HOST" default:"0.0.0.0"`
	Port string `envconfig:"PORT" required:"true"`
}

func NewInventoryHTTPConfig() (inventoryHTTPConfig, error) {
	var config inventoryHTTPConfig

	if err := envconfig.Process("INVENTORY_HTTP", &config); err != nil {
		return inventoryHTTPConfig{}, fmt.Errorf("process inventory http envconfig: %w", err)
	}
	if err := validateAddress(config.Host, config.Port); err != nil {
		return inventoryHTTPConfig{}, fmt.Errorf("validate inventory http config: %w", err)
	}

	return config, nil
}

func (c inventoryHTTPConfig) Address() string {
	return net.JoinHostPort(c.Host, c.Port)
}
