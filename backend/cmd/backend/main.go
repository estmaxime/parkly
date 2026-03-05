package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"parkly-backend/internal/domain/entities"
	repositories "parkly-backend/internal/repositories"
	services "parkly-backend/internal/services"
	httpserver "parkly-backend/internal/transport/http-server"
	handlers "parkly-backend/internal/transport/http-server/handlers"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type appConfig struct {
	FirestoreProjectID string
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

	firestoreClient, err := repositories.NewFirestoreClient(ctx, cfg.FirestoreProjectID)
	if err != nil {
		logger.Fatal("init firestore client", zap.Error(err))
	}
	defer func() {
		if err := firestoreClient.Close(); err != nil {
			logger.Error("close firestore client", zap.Error(err))
		}
	}()

	parkingRepo := repositories.NewParkingRepo(firestoreClient)
	parkingPhotoRepo := repositories.NewParkingPhotoRepo(firestoreClient)

	parkingService := services.NewParkingService(parkingRepo, parkingPhotoRepo, noopReviewReadRepository{})
	parkingPhotoService := services.NewParkingPhotoService(parkingPhotoRepo, parkingRepo)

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
		router.Shutdown()
		<-serverDone
	case <-serverDone:
		logger.Warn("http server stopped")
	}
}

func loadConfig() (appConfig, error) {
	cfg := appConfig{}

	cfg.FirestoreProjectID = strings.TrimSpace(firstNonEmpty(
		os.Getenv("FIREBASE_PROJECT_ID"),
		os.Getenv("FIRESTORE_PROJECT_ID"),
		os.Getenv("GOOGLE_CLOUD_PROJECT"),
		os.Getenv("GCP_PROJECT"),
	))
	if cfg.FirestoreProjectID == "" {
		return cfg, errors.New("missing firestore project id: set FIREBASE_PROJECT_ID (or FIRESTORE_PROJECT_ID/GOOGLE_CLOUD_PROJECT)")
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

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
