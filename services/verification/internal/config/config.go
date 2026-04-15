package config

import "github.com/kelseyhightower/envconfig"

// Config holds all runtime configuration for the verification service.
type Config struct {
	GRPCPort     string `envconfig:"GRPC_PORT" default:"50052"`
	IssuanceAddr string `envconfig:"ISSUANCE_ADDR" default:"issuance:50051"`
	LogLevel     string `envconfig:"LOG_LEVEL" default:"info"`
	LogFormat    string `envconfig:"LOG_FORMAT" default:"json"`
	// Phase 5: RedisAddr, CacheTTL
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	var c Config
	return &c, envconfig.Process("", &c)
}
