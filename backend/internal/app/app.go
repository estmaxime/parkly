package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"parkly-backend/internal/config"
	"parkly-backend/internal/services"
	httpserver "parkly-backend/internal/transport/http-server"
	"parkly-backend/internal/transport/http-server/handlers"
	"parkly-backend/pkg/storage"
	"syscall"
	"time"

	"go.uber.org/zap"
)

type App struct {
	cfg    *config.Config
	srv    *http.Server
	logger *zap.Logger

	// TODO: include here Config, logger, domain services if needed, main app runners, such as CLI, HTTP Server, GRPC server etc.
}

func InitApp(configPath string) (*App, error) {
	// TODO: read config, wire dependencies, return ready App struct
	panic("not implemented")
}

func (a *App) Run() {
	// TODO: start main entrypoint of app(HTTP server, GRPC server), crons if needed.
	logger, err := zap.NewProduction()
	if err != nil {
		panic(fmt.Sprintf("create logger: %v", err))
	}
	defer func() {
		_ = logger.Sync()
	}()

	cfg, err := config.Load()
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

	// TODO: call shutdown to shutdown all app dependencies and teardown resources
	a.shutdown()
	panic("not implemented")
}

func (a *App) shutdown() error {
	// TODO: Use context.Context to stop all app dependencies. All dependencies should be gracefully shutdown using go-native
	// graceful shutdown idiom with signal.NotifyContext()
	panic("not implemented")
}
