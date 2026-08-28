package config

import (
	"os"
	"testing"
	"time"
)

func TestLoad_Success(t *testing.T) {
	os.Setenv("DATABASE_URL", "postgres://test:test@localhost:5432/testdb")
	os.Setenv("SERVER_PORT", "9090")
	os.Setenv("LOG_LEVEL", "debug")
	os.Setenv("SESSION_TTL_HOURS", "24")
	os.Setenv("WORKER_INTERVAL_SECONDS", "30")
	defer func() {
		os.Unsetenv("DATABASE_URL")
		os.Unsetenv("SERVER_PORT")
		os.Unsetenv("LOG_LEVEL")
		os.Unsetenv("SESSION_TTL_HOURS")
		os.Unsetenv("WORKER_INTERVAL_SECONDS")
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.DatabaseURL != "postgres://test:test@localhost:5432/testdb" {
		t.Errorf("DatabaseURL = %s", cfg.DatabaseURL)
	}
	if cfg.ServerPort != "9090" {
		t.Errorf("ServerPort = %s, want 9090", cfg.ServerPort)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel = %s, want debug", cfg.LogLevel)
	}
	if cfg.SessionTTL != 24*time.Hour {
		t.Errorf("SessionTTL = %v, want 24h", cfg.SessionTTL)
	}
	if cfg.WorkerIntervalSeconds != 30 {
		t.Errorf("WorkerIntervalSeconds = %d, want 30", cfg.WorkerIntervalSeconds)
	}
}

func TestLoad_Defaults(t *testing.T) {
	os.Setenv("DATABASE_URL", "postgres://test:test@localhost:5432/testdb")
	defer os.Unsetenv("DATABASE_URL")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.ServerPort != "8080" {
		t.Errorf("ServerPort = %s, want 8080", cfg.ServerPort)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("LogLevel = %s, want info", cfg.LogLevel)
	}
	if cfg.SessionTTL != 168*time.Hour {
		t.Errorf("SessionTTL = %v, want 168h", cfg.SessionTTL)
	}
	if cfg.WorkerIntervalSeconds != 60 {
		t.Errorf("WorkerIntervalSeconds = %d, want 60", cfg.WorkerIntervalSeconds)
	}
}

func TestLoad_MissingDatabaseURL(t *testing.T) {
	os.Unsetenv("DATABASE_URL")

	_, err := Load()
	if err == nil {
		t.Error("expected error when DATABASE_URL is missing")
	}
}

func TestLoad_InvalidSessionTTL(t *testing.T) {
	os.Setenv("DATABASE_URL", "postgres://test:test@localhost:5432/testdb")
	os.Setenv("SESSION_TTL_HOURS", "invalid")
	defer func() {
		os.Unsetenv("DATABASE_URL")
		os.Unsetenv("SESSION_TTL_HOURS")
	}()

	_, err := Load()
	if err == nil {
		t.Error("expected error when SESSION_TTL_HOURS is invalid")
	}
}

func TestLoad_InvalidWorkerInterval(t *testing.T) {
	os.Setenv("DATABASE_URL", "postgres://test:test@localhost:5432/testdb")
	os.Setenv("WORKER_INTERVAL_SECONDS", "invalid")
	defer func() {
		os.Unsetenv("DATABASE_URL")
		os.Unsetenv("WORKER_INTERVAL_SECONDS")
	}()

	_, err := Load()
	if err == nil {
		t.Error("expected error when WORKER_INTERVAL_SECONDS is invalid")
	}
}
