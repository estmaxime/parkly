package app

import (
	"context"
	"fmt"
	"github.com/PureTeamLead/parkly/internal/config"
	httpserver "github.com/PureTeamLead/parkly/internal/transport/http-server"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handlers"
	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/PureTeamLead/parkly/pkg/validation"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
)

type App struct {
	cfg    *config.Config
	srv    *httpserver.Server
	logger *zap.Logger
	v      validation.Validator
	// TODO: include here Config, logger, domain services if needed, main app runners, such as CLI, HTTP Server, GRPC server etc.
}

func InitApp(configPath string) (*App, error) {
	const op = "app.InitApp"
	ctx := context.Background()

	v, err := validation.NewValidator()
	if err != nil {
		return nil, fmt.Errorf("%s: create validator: %w", op, err)
	}

	var logger *zap.Logger
	logger, err = zap.NewProduction()
	if err != nil {
		return nil, fmt.Errorf("%s: init logger: %w", op, err)
	}
	//defer func() {
	//	_ = logger.Sync()
	//}()

	var cfg *config.Config
	cfg, err = config.Load(configPath, v)
	if err != nil {
		return nil, fmt.Errorf("%s: load config: %w", op, err)
	}

	// TODO: add storage interface
	var store *postgres.DB
	store, err = postgres.New(ctx, cfg.DB)
	if err != nil {
		return nil, fmt.Errorf("%s: init storage: %w", op, err)
	}

	_ = store

	h := handlers.NewHandler(
		nil,
		nil,
		//parkingService,
		//parkingPhotoService,
		logger,
		cfg.SigningKey,
	)
	router := httpserver.NewRouter(h)
	server := httpserver.NewServer(cfg.HTTP, router, logger)

	return &App{
		v:      v,
		srv:    server,
		logger: logger,
		cfg:    cfg,
	}, nil
}

func (a *App) Run() {
	// TODO: start main entrypoint of app(HTTP server, GRPC server), crons if needed.

	// TODO: to shutdown
	//defer func() {
	//	if err := store.Close(); err != nil {
	//		logger.Error("close storage", zap.String("driver", store.Driver()), zap.Error(err))
	//	}
	//}()

	// TODO: populate logs
	a.logger.Info("storage ready")

	serverDone := make(chan struct{})
	go func() {
		defer close(serverDone)
		a.logger.Info(
			"starting http server",
			zap.String("host", a.cfg.HTTP.Host),
			zap.String("port", a.cfg.HTTP.Port),
		)
		a.srv.Run()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	select {
	case sig := <-sigCh:
		a.logger.Info("shutdown signal received", zap.String("signal", sig.String()))
		signal.Stop(sigCh)
		//server.Shutdown()
		select {
		case <-serverDone:
		case <-time.After(5 * time.Second):
			a.logger.Warn("server did not stop within timeout after shutdown")
		}
	case <-serverDone:
		a.logger.Warn("http server stopped")
	}

	// TODO: call shutdown to shutdown all app dependencies and teardown resources
	a.shutdown()
	panic("not implemented")
}

func (a *App) shutdown() error {
	// TODO: sync logger
	// TODO: Use context.Context to stop all app dependencies. All dependencies should be gracefully shutdown using go-native
	// graceful shutdown idiom with signal.NotifyContext()
	panic("not implemented")
}
