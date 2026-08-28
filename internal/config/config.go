package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds application configuration.
type Config struct {
	DatabaseURL          string
	ServerPort           string
	LogLevel             string
	SessionTTL           time.Duration
	WorkerIntervalSeconds int
}

// Load loads configuration from environment variables.
func Load() (*Config, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL environment variable is required")
	}

	serverPort := os.Getenv("SERVER_PORT")
	if serverPort == "" {
		serverPort = "8080"
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}

	sessionTTLHours := 168 // 7 days default
	if ttlStr := os.Getenv("SESSION_TTL_HOURS"); ttlStr != "" {
		parsed, err := strconv.Atoi(ttlStr)
		if err != nil {
			return nil, fmt.Errorf("invalid SESSION_TTL_HOURS: %w", err)
		}
		sessionTTLHours = parsed
	}

	workerInterval := 60 // 60 seconds default
	if intervalStr := os.Getenv("WORKER_INTERVAL_SECONDS"); intervalStr != "" {
		parsed, err := strconv.Atoi(intervalStr)
		if err != nil {
			return nil, fmt.Errorf("invalid WORKER_INTERVAL_SECONDS: %w", err)
		}
		workerInterval = parsed
	}

	return &Config{
		DatabaseURL:           databaseURL,
		ServerPort:            serverPort,
		LogLevel:              logLevel,
		SessionTTL:            time.Duration(sessionTTLHours) * time.Hour,
		WorkerIntervalSeconds: workerInterval,
	}, nil
}
