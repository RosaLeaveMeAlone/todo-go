// Package config loads the application configuration from the environment.
package config

import "os"

// Config holds every value the application reads from the environment.
type Config struct {
	Port string
}

// Load reads the configuration from the environment, falling back to defaults.
func Load() Config {
	return Config{
		Port: getEnv("PORT", "8080"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
