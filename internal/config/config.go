package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	Environment string
	DatabaseURL string
}

func Load() (*Config, error) {
	//.env is optional in production, so we will not look for any error if it fails
	_ = godotenv.Load()

	cfg := &Config{
		Port:        GetEnv("PORT", "8000"),
		Environment: GetEnv("ENVIRONMENT", "dev"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	return cfg, nil
}

func GetEnv(key, fallbackValue string) string {
	value, exist := os.LookupEnv(key)
	if !exist {
		return fallbackValue
	}

	return value
}
