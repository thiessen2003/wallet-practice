package config

import "github.com/kelseyhightower/envconfig"

// Config holds all runtime configuration for the gateway service.
type Config struct {
	HTTPPort         string `envconfig:"HTTP_PORT" default:"8080"`
	IssuanceAddr     string `envconfig:"ISSUANCE_ADDR" default:"issuance:50051"`
	VerificationAddr string `envconfig:"VERIFICATION_ADDR" default:"verification:50052"`
	WorkerAddr       string `envconfig:"WORKER_ADDR" default:"worker:50053"`
	LogLevel         string `envconfig:"LOG_LEVEL" default:"info"`
	LogFormat        string `envconfig:"LOG_FORMAT" default:"json"`
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	var c Config
	return &c, envconfig.Process("", &c)
}
