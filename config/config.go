package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	HTTP     HTTPConfig
	Postgres PostgresConfig
	Internal InternalConfig
	Research ResearchConfig
}

type HTTPConfig struct {
	Addr string
}

type PostgresConfig struct {
	URL string
}

type InternalConfig struct {
	Token string
}

type ResearchConfig struct {
	TimeoutSeconds int
}

func Load() (Config, error) {
	cfg := Config{
		HTTP:     HTTPConfig{Addr: envOr("HTTP_ADDR", ":8080")},
		Postgres: PostgresConfig{URL: os.Getenv("DATABASE_URL")},
		Internal: InternalConfig{Token: os.Getenv("INTERNAL_TOKEN")},
		Research: ResearchConfig{TimeoutSeconds: envIntOr("RESEARCH_TIMEOUT_SECONDS", 300)},
	}
	if cfg.Postgres.URL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if cfg.Internal.Token == "" {
		return Config{}, errors.New("INTERNAL_TOKEN is required")
	}
	return cfg, nil
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envIntOr(key string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}
