package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPHost string
	HTTPPort string
	Postgres PostgresConfig
	SQLDir   string
}

type PostgresConfig struct {
	User     string
	Password string
	DB       string
	Port     string
	Host     string
}

func Load() (Config, error) {
	if err := godotenv.Load(".env"); err != nil {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	cfg := Config{
		HTTPHost: envOrDefault("HTTP_HOST", "127.0.0.1"),
		HTTPPort: os.Getenv("HTTP_PORT"),
		SQLDir:   os.Getenv("POSTGRES_SQL_DIR"),
		Postgres: PostgresConfig{
			User:     os.Getenv("POSTGRES_USER"),
			Password: os.Getenv("POSTGRES_PASSWORD"),
			DB:       os.Getenv("POSTGRES_DB"),
			Port:     os.Getenv("POSTGRES_PORT"),
			Host:     envOrDefault("POSTGRES_HOST", "127.0.0.1"),
		},
	}

	if cfg.HTTPPort == "" {
		return Config{}, fmt.Errorf("HTTP_PORT is required")
	}
	if cfg.Postgres.User == "" {
		return Config{}, fmt.Errorf("POSTGRES_USER is required")
	}
	if cfg.Postgres.Password == "" {
		return Config{}, fmt.Errorf("POSTGRES_PASSWORD is required")
	}
	if cfg.Postgres.DB == "" {
		return Config{}, fmt.Errorf("POSTGRES_DB is required")
	}
	if cfg.Postgres.Port == "" {
		return Config{}, fmt.Errorf("POSTGRES_PORT is required")
	}

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
