package config

import (
	"fmt"
	"os"
)

// Config holds runtime configuration loaded from environment variables,
// per the env-var-based configuration management approach decided in
// nfr-design/logical-components.md.
type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
	LogLevel    string
}

// Load reads configuration from environment variables and validates
// that the required values are present.
func Load() (*Config, error) {
	cfg := &Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL environment variable is required")
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET environment variable is required")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
