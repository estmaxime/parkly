package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	httpserver "parkly-backend/internal/transport/http-server"
	"parkly-backend/pkg/storage"
)

type Config struct {
	StorageDriver      string
	FirestoreProjectID string
	DB                 storage.DBConfig
	SigningKey         string
	HTTP               httpserver.ServerConfig
}

func LoadFromEnv() (Config, error) {
	cfg := Config{}

	cfg.StorageDriver = strings.ToLower(strings.TrimSpace(firstNonEmpty(
		os.Getenv("STORAGE_DRIVER"),
		os.Getenv("STORAGE_BACKEND"),
	)))
	if cfg.StorageDriver == "" {
		cfg.StorageDriver = "firestore"
	}

	switch cfg.StorageDriver {
	case "firestore":
		cfg.FirestoreProjectID = strings.TrimSpace(firstNonEmpty(
			os.Getenv("FIREBASE_PROJECT_ID"),
			os.Getenv("FIRESTORE_PROJECT_ID"),
			os.Getenv("GOOGLE_CLOUD_PROJECT"),
			os.Getenv("GCP_PROJECT"),
		))
		if cfg.FirestoreProjectID == "" {
			return cfg, errors.New("missing firestore project id: set FIREBASE_PROJECT_ID (or FIRESTORE_PROJECT_ID/GOOGLE_CLOUD_PROJECT)")
		}
	case "postgres":
		cfg.DB.URL = strings.TrimSpace(firstNonEmpty(
			os.Getenv("DB_URL"),
			os.Getenv("POSTGRES_URL"),
			os.Getenv("POSTGRES_DSN"),
		))
		if cfg.DB.URL == "" {
			return cfg, errors.New("missing postgres dsn: set DB_URL (or POSTGRES_URL/POSTGRES_DSN)")
		}

		maxOpenConns, err := parseIntWithDefault(10, os.Getenv("DB_MAX_OPEN_CONNS"), os.Getenv("POSTGRES_MAX_OPEN_CONNS"))
		if err != nil {
			return cfg, fmt.Errorf("parse db max open conns: %w", err)
		}
		maxIdleConns, err := parseIntWithDefault(5, os.Getenv("DB_MAX_IDLE_CONNS"), os.Getenv("POSTGRES_MAX_IDLE_CONNS"))
		if err != nil {
			return cfg, fmt.Errorf("parse db max idle conns: %w", err)
		}
		connMaxLifetime, err := parseDurationWithDefault(10*time.Minute, os.Getenv("DB_CONN_MAX_LIFETIME"), os.Getenv("POSTGRES_CONN_MAX_LIFETIME"))
		if err != nil {
			return cfg, fmt.Errorf("parse db conn max lifetime: %w", err)
		}

		cfg.DB.MaxOpenConns = maxOpenConns
		cfg.DB.MaxIdleConns = maxIdleConns
		cfg.DB.ConnMaxLifetime = connMaxLifetime
	default:
		return cfg, fmt.Errorf("invalid STORAGE_DRIVER %q: allowed values are firestore or postgres", cfg.StorageDriver)
	}

	cfg.SigningKey = firstNonEmpty(
		os.Getenv("SIGNING_KEY"),
		os.Getenv("JWT_SIGNING_KEY"),
	)

	host := strings.TrimSpace(firstNonEmpty(os.Getenv("HTTP_HOST"), os.Getenv("SERV_HOST")))
	if host == "" {
		host = "0.0.0.0"
	}

	port := strings.TrimSpace(firstNonEmpty(os.Getenv("HTTP_PORT"), os.Getenv("SERV_PORT"), os.Getenv("PORT")))
	if port == "" {
		port = "8080"
	}

	rwTimeout, err := parseDurationWithDefault(15*time.Second, os.Getenv("HTTP_RW_TIMEOUT"), os.Getenv("RW_TIMEOUT"))
	if err != nil {
		return cfg, fmt.Errorf("parse rw timeout: %w", err)
	}

	idleTimeout, err := parseDurationWithDefault(60*time.Second, os.Getenv("HTTP_IDLE_TIMEOUT"), os.Getenv("IDLE_TIMEOUT"))
	if err != nil {
		return cfg, fmt.Errorf("parse idle timeout: %w", err)
	}

	cfg.HTTP = httpserver.ServerConfig{
		Host:        host,
		Port:        port,
		RWTimeout:   rwTimeout,
		IdleTimeout: idleTimeout,
	}

	return cfg, nil
}

func parseDurationWithDefault(defaultValue time.Duration, candidates ...string) (time.Duration, error) {
	value := strings.TrimSpace(firstNonEmpty(candidates...))
	if value == "" {
		return defaultValue, nil
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("invalid duration %q", value)
	}
	return duration, nil
}

func parseIntWithDefault(defaultValue int, candidates ...string) (int, error) {
	value := strings.TrimSpace(firstNonEmpty(candidates...))
	if value == "" {
		return defaultValue, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid int %q", value)
	}
	return parsed, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
