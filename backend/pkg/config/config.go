package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	Port        string
	DSN         string
	JWTSecret   string
	JWTTTLHours int
	GinMode     string
	CORSOrigin  string
}

func Load() (*Config, error) {
	ttl, _ := strconv.Atoi(getEnv("JWT_TTL_HOURS", "24"))

	cfg := &Config{
		Port:        getEnv("PORT", "8080"),
		DSN:         os.Getenv("DB_DSN"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		JWTTTLHours: ttl,
		GinMode:     getEnv("GIN_MODE", "debug"),
		CORSOrigin:  getEnv("CORS_ORIGIN", "http://localhost:5173"),
	}

	if cfg.DSN == "" {
		return nil, errors.New("DB_DSN is required")
	}
	if cfg.JWTSecret == "" {
		return nil, errors.New("JWT_SECRET is required")
	}
	if len(cfg.JWTSecret) < 32 {
		return nil, errors.New("JWT_SECRET must be at least 32 characters")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
