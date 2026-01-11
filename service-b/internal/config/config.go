package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPPort string
	ServiceAURL string
	OTLPEndpoint string
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		HTTPPort:  os.Getenv("PORT"),
		ServiceAURL: os.Getenv("SERVICE_A_URL"),
		OTLPEndpoint: os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"),
	}

	if cfg.ServiceAURL == "" {
		return nil, errors.New("SERVICE_A_URL is missing")
	}

	if cfg.HTTPPort == "" {
		cfg.HTTPPort = "8081"
	}

	if cfg.OTLPEndpoint == "" {
		cfg.OTLPEndpoint = "localhost:4317"
	}

	return cfg, nil
}
