package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"parkly-backend/internal/config"
	"parkly-backend/internal/domain/entities"
	services "parkly-backend/internal/services"
	httpserver "parkly-backend/internal/transport/http-server"
	handlers "parkly-backend/internal/transport/http-server/handlers"
	"parkly-backend/pkg/storage"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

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

	cfg, err := config.LoadFromEnv()
	if err != nil {
		logger.Fatal("load config", zap.Error(err))
	}

	ctx := context.Background()
	store, err := storage.New(ctx, storage.Config{
		Driver:             cfg.StorageDriver,
		FirestoreProjectID: cfg.FirestoreProjectID,
		DB:                 cfg.DB,
	})
	if err != nil {
		logger.Fatal("init storage", zap.Error(err))
	}
	defer func() {
		if err := store.Close(); err != nil {
			logger.Error("close storage", zap.String("driver", store.Driver()), zap.Error(err))
		}
	}()

	logger.Info("storage ready", zap.String("driver", store.Driver()))

	parkingService := services.NewParkingService(
		store.ParkingRepository(),
		store.PhotoReadRepository(),
		noopReviewReadRepository{},
	)
	parkingPhotoService := services.NewParkingPhotoService(
		store.ParkingPhotoRepository(),
		store.ParkingOwnerChecker(),
	)

	h := handlers.NewHandler(
		parkingService,
		parkingPhotoService,
		logger,
		cfg.SigningKey,
	)

	router := httpserver.NewRouter(h)
	server := httpserver.NewServer(cfg.HTTP, router, logger)

	serverDone := make(chan struct{})
	go func() {
		defer close(serverDone)
		logger.Info(
			"starting http server",
			zap.String("host", cfg.HTTP.Host),
			zap.String("port", cfg.HTTP.Port),
		)
		server.Run()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	select {
	case sig := <-sigCh:
		logger.Info("shutdown signal received", zap.String("signal", sig.String()))
		signal.Stop(sigCh)
		server.Shutdown()
		select {
		case <-serverDone:
		case <-time.After(5 * time.Second):
			logger.Warn("server did not stop within timeout after shutdown")
		}
	case <-serverDone:
		logger.Warn("http server stopped")
	}
}
