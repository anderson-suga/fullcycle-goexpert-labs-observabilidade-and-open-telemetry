package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	WeatherAPIKey string
	HTTPPort      string
	BaseURL       string
	OTLPEndpoint  string
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		WeatherAPIKey: os.Getenv("WEATHER_API_KEY"),
		HTTPPort:      os.Getenv("PORT"),
		BaseURL:       os.Getenv("SERVICE_B_URL"),
		OTLPEndpoint:  os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"),
	}

	if cfg.WeatherAPIKey == "" {
		return nil, errors.New("WEATHER_API_KEY is missing")
	}

	if cfg.HTTPPort == "" {
		cfg.HTTPPort = "8080"
	}

	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://localhost:8081"
	}

	if cfg.OTLPEndpoint == "" {
		cfg.OTLPEndpoint = "localhost:4317"
	}

	return cfg, nil
}