package dispatcher

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Config)
	}{
		{name: "worker id is required", mutate: func(config *Config) {
			config.WorkerID = " "
		}},
		{name: "poll interval must be positive", mutate: func(config *Config) {
			config.PollInterval = 0
		}},
		{name: "publish timeout must be positive", mutate: func(config *Config) {
			config.PublishTimeout = 0
		}},
		{name: "lease duration must exceed publish timeout", mutate: func(config *Config) {
			config.LeaseDuration = config.PublishTimeout
		}},
		{name: "base backoff must be positive", mutate: func(config *Config) {
			config.BaseBackoff = 0
		}},
		{name: "max backoff must not be less than base backoff", mutate: func(config *Config) {
			config.MaxBackoff = config.BaseBackoff / 2
		}},
		{name: "max attempts must be positive", mutate: func(config *Config) {
			config.MaxAttempts = 0
		}},
	}

	require.NoError(t, dispatcherConfig().Validate())

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := dispatcherConfig()
			tt.mutate(&config)

			require.Error(t, config.Validate())
		})
	}
}
