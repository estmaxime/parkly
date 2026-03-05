package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"parkly-backend/internal/domain/entities"
	repositories "parkly-backend/internal/repositories"
	services "parkly-backend/internal/services"
	httpserver "parkly-backend/internal/transport/http-server"
	handlers "parkly-backend/internal/transport/http-server/handlers"
	"parkly-backend/pkg/postgre"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type appConfig struct {
	StorageDriver      string
	FirestoreProjectID string
	DB                 postgre.DBConfig
	SigningKey         string
	HTTP               httpserver.AppConfig
}

type noopReviewReadRepository struct{}

func (noopReviewReadRepository) GetByParkingID(context.Context, uuid.UUID) ([]*entities.Review, error) {
	return []*entities.Review{}, nil
}

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		panic(fmt.Sprintf("create logger: %v", err))
	}
	defer func() {
		_ = logger.Sync()
	}()

	cfg, err := loadConfig()
	if err != nil {
		logger.Fatal("load config", zap.Error(err))
	}

	ctx := context.Background()

	logger.Info("selected storage driver", zap.String("driver", cfg.StorageDriver))

	var parkingRepo services.ParkingRepository
	var parkingPhotoReadRepo services.PhotoReadRepository
	var parkingPhotoWriteRepo services.ParkingPhotoRepository
	var parkingOwnerChecker services.ParkingOwnerChecker

	switch cfg.StorageDriver {
	case "postgres":
		db, err := postgre.NewPostgres(ctx, cfg.DB)
		if err != nil {
			logger.Fatal("init postgres client", zap.Error(err))
		}
		defer func() {
			if err := db.Close(); err != nil {
				logger.Error("close postgres client", zap.Error(err))
			}
		}()

		parkingPostgresRepo := repositories.NewParkingPostgresRepo(db)
		parkingPhotoPostgresRepo := repositories.NewParkingPhotoPostgresRepo(db)

		parkingRepo = parkingPostgresRepo
		parkingPhotoReadRepo = parkingPhotoPostgresRepo
		parkingPhotoWriteRepo = parkingPhotoPostgresRepo
		parkingOwnerChecker = parkingPostgresRepo
	case "firestore":
		firestoreClient, err := repositories.NewFirestoreClient(ctx, cfg.FirestoreProjectID)
		if err != nil {
			logger.Fatal("init firestore client", zap.Error(err))
		}
		defer func() {
			if err := firestoreClient.Close(); err != nil {
				logger.Error("close firestore client", zap.Error(err))
			}
		}()

		parkingFirestoreRepo := repositories.NewParkingRepo(firestoreClient)
		parkingPhotoFirestoreRepo := repositories.NewParkingPhotoRepo(firestoreClient)

		parkingRepo = parkingFirestoreRepo
		parkingPhotoReadRepo = parkingPhotoFirestoreRepo
		parkingPhotoWriteRepo = parkingPhotoFirestoreRepo
		parkingOwnerChecker = parkingFirestoreRepo
	default:
		logger.Fatal("unsupported storage driver", zap.String("driver", cfg.StorageDriver))
	}

	parkingService := services.NewParkingService(parkingRepo, parkingPhotoReadRepo, noopReviewReadRepository{})
	parkingPhotoService := services.NewParkingPhotoService(parkingPhotoWriteRepo, parkingOwnerChecker)

	h := handlers.NewHandler(
		parkingService,
		parkingPhotoService,
		logger,
		cfg.SigningKey,
	)

	router := httpserver.NewRouter(cfg.HTTP, h, logger)

	serverDone := make(chan struct{})
	go func() {
		defer close(serverDone)
		logger.Info(
			"starting http server",
			zap.String("host", cfg.HTTP.Host),
			zap.String("port", cfg.HTTP.Port),
		)
		router.Run()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	select {
	case sig := <-sigCh:
		logger.Info("shutdown signal received", zap.String("signal", sig.String()))
		signal.Stop(sigCh)
		router.Shutdown()
		select {
		case <-serverDone:
		case <-time.After(5 * time.Second):
			logger.Warn("server did not stop within timeout after shutdown")
		}
	case <-serverDone:
		logger.Warn("http server stopped")
	}
}

func loadConfig() (appConfig, error) {
	cfg := appConfig{}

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

	cfg.HTTP = httpserver.AppConfig{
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
