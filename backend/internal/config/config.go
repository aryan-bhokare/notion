// Package config loads all app configuration from environment variables.
// Why env vars and not a config file: they work the same in local dev, CI,
// and production without any code changes (the 12-factor app principle).
package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds every setting the app needs. One struct, one place — no magic globals.
type Config struct {
	Port    string
	Env     string
	IsProd  bool

	DatabaseURL string

	RedisURL string

	Storage StorageConfig
	JWT     JWTConfig
	OpenAI  OpenAIConfig
}

type StorageConfig struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Bucket    string
	UseSSL    bool
}

type JWTConfig struct {
	Secret      string
	ExpiryHours int
}

type OpenAIConfig struct {
	APIKey string
}

// Load reads environment variables and returns a populated Config.
// It fails fast if a required variable is missing — better to crash at startup
// than to discover a missing secret mid-request.
func Load() (*Config, error) {
	jwtExpiry, err := strconv.Atoi(getEnv("JWT_EXPIRY_HOURS", "72"))
	if err != nil {
		return nil, fmt.Errorf("JWT_EXPIRY_HOURS must be a number: %w", err)
	}

	env := getEnv("ENV", "development")

	cfg := &Config{
		Port:        getEnv("PORT", "8080"),
		Env:         env,
		IsProd:      env == "production",
		DatabaseURL: requireEnv("DATABASE_URL"),
		RedisURL:    getEnv("REDIS_URL", "redis://localhost:6379"),
		Storage: StorageConfig{
			Endpoint:  requireEnv("STORAGE_ENDPOINT"),
			AccessKey: requireEnv("STORAGE_ACCESS_KEY"),
			SecretKey: requireEnv("STORAGE_SECRET_KEY"),
			Bucket:    getEnv("STORAGE_BUCKET", "notion-files"),
			UseSSL:    getEnv("STORAGE_USE_SSL", "false") == "true",
		},
		JWT: JWTConfig{
			Secret:      requireEnv("JWT_SECRET"),
			ExpiryHours: jwtExpiry,
		},
		OpenAI: OpenAIConfig{
			APIKey: getEnv("OPENAI_API_KEY", ""),
		},
	}

	return cfg, nil
}

// getEnv returns the env var value or a fallback default.
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// requireEnv panics with a clear message if a required env var is missing.
// Panicking at startup is intentional — a missing secret should stop the server.
func requireEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("required environment variable %q is not set", key))
	}
	return v
}
