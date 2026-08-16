package config

import (
	"os"
)

const (
	DefaultPort         = "18010"
	DefaultDatabasePath = "contacts.db"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	Port         string
	DatabasePath string
}

// Load returns a Config with environment overrides applied.
func Load() Config {
	return Config{
		Port:         getEnv("HTTP_PORT", DefaultPort),
		DatabasePath: getEnv("DB_PATH", DefaultDatabasePath),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
