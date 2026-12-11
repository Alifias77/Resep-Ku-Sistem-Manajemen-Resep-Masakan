package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds application configuration loaded from environment variables.
type Config struct {
	AppPort         string
	DBHost          string
	DBPort          string
	DBUser          string
	DBPassword      string
	DBName          string
	JWTSecret       string
	JWTExpiresHours int
}

// Load reads environment variables (optionally from .env) and validates required settings.
func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load .env file: %w", err)
	}

	expiresHours, err := getPositiveIntEnv("JWT_EXPIRES_HOURS", 24)
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		AppPort:         getEnvOrDefault("APP_PORT", "8080"),
		DBHost:          getEnvOrDefault("DB_HOST", "127.0.0.1"),
		DBPort:          getEnvOrDefault("DB_PORT", "3306"),
		DBUser:          strings.TrimSpace(os.Getenv("DB_USER")),
		DBPassword:      os.Getenv("DB_PASSWORD"),
		DBName:          strings.TrimSpace(os.Getenv("DB_NAME")),
		JWTSecret:       strings.TrimSpace(os.Getenv("JWT_SECRET")),
		JWTExpiresHours: expiresHours,
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) validate() error {
	var missing []string
	if c.DBUser == "" {
		missing = append(missing, "DB_USER")
	}
	if c.DBName == "" {
		missing = append(missing, "DB_NAME")
	}
	if c.JWTSecret == "" {
		missing = append(missing, "JWT_SECRET")
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}
	return nil
}

func getEnvOrDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func getPositiveIntEnv(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	val, err := strconv.Atoi(raw)
	if err != nil || val <= 0 {
		return 0, fmt.Errorf("invalid %s: must be a positive integer", key)
	}
	return val, nil
}
