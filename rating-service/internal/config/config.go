// Package config provides application configuration management.
package config

import (
	"log/slog"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// LogConfig holds logging configuration options.
type LogConfig struct {
	Level string // DEBUG, INFO, WARN, ERROR
}

// Config holds the application configuration values.
type Config struct {
	DBSource               string
	NotificationServiceURL string
	Log                    LogConfig
}

// getEnvWithDefault returns environment variable value or default if not set.
func getEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// GetLogLevel converts string log level to slog.Level.
func (c LogConfig) GetLogLevel() slog.Level {
	switch strings.ToUpper(c.Level) {
	case "DEBUG":
		return slog.LevelDebug
	case "INFO":
		return slog.LevelInfo
	case "WARN":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// LoadConfig loads configuration from environment variables and .env file.
func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		slog.Debug("No .env file found, using environment variables")
	}

	return &Config{
		DBSource:               os.Getenv("DB_SOURCE"),
		NotificationServiceURL: os.Getenv("NOTIFICATION_SERVICE_URL"),
		Log: LogConfig{
			Level: getEnvWithDefault("LOG_LEVEL", "INFO"),
		},
	}
}
