package core_http_server

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Addr            string        `envconfig:"ADDR" required:"true"`
	ShutdownTimeout time.Duration `envconfig:"SHUTDOWN_TIMEOUT" required:"true"`
	AllowedOrigins  []string      `ignored:"true"`
}

type corsConfig struct {
	AllowedOrigins []string `envconfig:"ALLOWED_ORIGINS"`
}

func NewConfig() (Config, error) {
	var config Config

	if err := envconfig.Process("HTTP", &config); err != nil {
		return Config{}, fmt.Errorf("process envconfig: %w", err)
	}

	var cors corsConfig
	if err := envconfig.Process("", &cors); err != nil {
		return Config{}, fmt.Errorf("process cors envconfig: %w", err)
	}
	config.AllowedOrigins = cors.AllowedOrigins

	return config, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		err = fmt.Errorf("get HTTP server config: %w", err)
		panic(err)
	}

	return config
}
