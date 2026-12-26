// Package config loads the application configuration from the environment.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

// ErrMissingDatabaseURL is returned when DATABASE_URL is not set.
var (
	ErrMissingDatabaseURL = errors.New("DATABASE_URL is required")
	ErrMissingJWTSecret   = errors.New("JWT_SECRET is required")
)

const (
	defaultPort       = "8080"
	defaultJWTTTL     = 24 * time.Hour
	defaultDBMaxConns = 25
	defaultDBMinConns = 5
)

// Config holds every value the application reads from the environment.
type Config struct {
	Port        string
	DatabaseURL string
	DBMaxConns  int32
	DBMinConns  int32
	JWTSecret   string
	JWTTTL      time.Duration
}

// Load reads the configuration from the environment. It fails when a required
// value is missing or malformed, so the application never starts
// half-configured.
func Load() (Config, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return Config{}, ErrMissingDatabaseURL
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return Config{}, ErrMissingJWTSecret
	}

	jwtTTL, err := getEnvDuration("JWT_TTL", defaultJWTTTL)
	if err != nil {
		return Config{}, err
	}

	maxConns, err := getEnvInt32("DB_MAX_CONNS", defaultDBMaxConns)
	if err != nil {
		return Config{}, err
	}

	minConns, err := getEnvInt32("DB_MIN_CONNS", defaultDBMinConns)
	if err != nil {
		return Config{}, err
	}

	if maxConns < 1 {
		return Config{}, fmt.Errorf("DB_MAX_CONNS must be at least 1, got %d", maxConns)
	}

	if minConns > maxConns {
		return Config{}, fmt.Errorf(
			"DB_MIN_CONNS (%d) cannot be greater than DB_MAX_CONNS (%d)", minConns, maxConns)
	}

	return Config{
		Port:        getEnv("PORT", defaultPort),
		DatabaseURL: databaseURL,
		DBMaxConns:  maxConns,
		DBMinConns:  minConns,
		JWTSecret:   jwtSecret,
		JWTTTL:      jwtTTL,
	}, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

func getEnvInt32(key string, fallback int32) (int32, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}

	value, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("%s must be a whole number, got %q: %w", key, raw, err)
	}

	return int32(value), nil
}

func getEnvDuration(key string, fallback time.Duration) (time.Duration, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}

	value, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration such as 24h or 30m, got %q: %w", key, raw, err)
	}

	return value, nil
}
