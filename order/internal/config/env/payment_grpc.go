package env

import (
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type paymentGRPCConfig struct {
	Host         string        `envconfig:"HOST" required:"true"`
	Port         string        `envconfig:"PORT" required:"true"`
	TimeoutValue time.Duration `envconfig:"TIMEOUT" default:"5s"`
}

func NewPaymentGRPCConfig() (paymentGRPCConfig, error) {
	var config paymentGRPCConfig

	if err := envconfig.Process("PAYMENT_GRPC", &config); err != nil {
		return paymentGRPCConfig{}, fmt.Errorf("process payment grpc envconfig: %w", err)
	}
	if err := validateAddress(config.Host, config.Port); err != nil {
		return paymentGRPCConfig{}, fmt.Errorf("validate payment grpc address: %w", err)
	}
	if config.TimeoutValue <= 0 {
		return paymentGRPCConfig{}, errors.New("payment grpc timeout must be positive")
	}

	return config, nil
}

func (c paymentGRPCConfig) Address() string {
	return net.JoinHostPort(c.Host, c.Port)
}

func (c paymentGRPCConfig) Timeout() time.Duration {
	return c.TimeoutValue
}
