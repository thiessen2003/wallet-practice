package telemetry

import (
	"os"
	"time"

	"github.com/rs/zerolog"
)

// New returns a zerolog.Logger configured for the named service.
// LOG_LEVEL controls verbosity (debug, info, warn, error); defaults to info.
// LOG_FORMAT=text enables a human-readable ConsoleWriter for local dev; default is JSON.
func New(service string) zerolog.Logger {
	level, err := zerolog.ParseLevel(os.Getenv("LOG_LEVEL"))
	if err != nil {
		level = zerolog.InfoLevel
	}

	var base zerolog.Logger
	if os.Getenv("LOG_FORMAT") == "text" {
		base = zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339})
	} else {
		base = zerolog.New(os.Stdout)
	}

	return base.
		Level(level).
		With().
		Timestamp().
		Str("service", service).
		Logger()
}
