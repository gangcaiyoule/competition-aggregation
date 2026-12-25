package config

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	HTTP     HTTPConfig
	Postgres PostgresConfig
	Internal InternalConfig
	Research ResearchConfig
}

type HTTPConfig struct{ Addr string }
type PostgresConfig struct{ URL string }
type InternalConfig struct{ Token string }
type ResearchConfig struct {
	TimeoutSeconds int
	AgentScript    string
	BaseURL        string
	APIKey         string
	Model          string
	MaxTurns       int
}

func Load() (Config, error) {
	_ = loadDotEnv(".env")
	cfg := Config{
		HTTP:     HTTPConfig{Addr: envOr("HTTP_ADDR", ":8080")},
		Postgres: PostgresConfig{URL: os.Getenv("DATABASE_URL")},
		Internal: InternalConfig{Token: os.Getenv("INTERNAL_TOKEN")},
		Research: ResearchConfig{
			TimeoutSeconds: envIntOr("RESEARCH_TIMEOUT_SECONDS", 300),
			AgentScript:    envOr("AGENT_SCRIPT", filepath.FromSlash("agent/run.mjs")),
			BaseURL:        envOr("TOKENDANCE_BASE_URL", "https://tokendance.space/gateway"),
			APIKey:         os.Getenv("TOKENDANCE_API_KEY"),
			Model:          envOr("TOKENDANCE_MODEL", "deepseek-v4.1-flash-1017"),
			MaxTurns:       envIntOr("AGENT_MAX_TURNS", 8),
		},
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

func loadDotEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), "\"'")
		if key != "" {
			if _, exists := os.LookupEnv(key); !exists {
				_ = os.Setenv(key, value)
			}
		}
	}
	return scanner.Err()
}
