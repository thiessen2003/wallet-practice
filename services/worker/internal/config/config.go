package config

import "github.com/kelseyhightower/envconfig"

// Config holds all runtime configuration for the worker service.
type Config struct {
	GRPCPort  string `envconfig:"GRPC_PORT" default:"50053"`
	LogLevel  string `envconfig:"LOG_LEVEL" default:"info"`
	LogFormat string `envconfig:"LOG_FORMAT" default:"json"`
	// Phase 5: RedisAddr, Concurrency
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	var c Config
	return &c, envconfig.Process("", &c)
}
