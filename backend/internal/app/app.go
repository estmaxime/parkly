package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/config"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/postgres"
	httpserver "github.com/PureTeamLead/parkly/internal/transport/http-server"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handlers"
	pgstore "github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/PureTeamLead/parkly/pkg/validation"
	"go.uber.org/zap"
)

type App struct {
	cfg    *config.Config
	srv    *httpserver.Server
	store  *pgstore.DB
	logger *zap.Logger
}

func InitApp(configPath string) (*App, error) {
	const op = "app.InitApp"
	ctx := context.Background()

	v, err := validation.NewValidator()
	if err != nil {
		return nil, fmt.Errorf("%s: create validator: %w", op, err)
	}

	logger, err := zap.NewProduction()
	if err != nil {
		return nil, fmt.Errorf("%s: init logger: %w", op, err)
	}

	cfg, err := config.Load(configPath, v)
	if err != nil {
		return nil, fmt.Errorf("%s: load config: %w", op, err)
	}

	store, err := pgstore.New(ctx, cfg.DB)
	if err != nil {
		return nil, fmt.Errorf("%s: init storage: %w", op, err)
	}

	// Repositories
	userRepo := postgres.NewUserRepository(store)
	refreshTokenRepo := postgres.NewRefreshTokenRepository(store)
	oauthProviderRepo := postgres.NewOAuthProviderRepository(store)

	// Services
	userService := application.NewUserService(
		userRepo,
		refreshTokenRepo,
		oauthProviderRepo,
		cfg.JWT.SigningKey,
		cfg.JWT.AccessTokenDuration,
		cfg.JWT.RefreshTokenDuration,
	)

	// Cookie settings
	cookieSettings := handlers.CookieSettings{
		Secure: cfg.Cookie.Secure,
		Domain: cfg.Cookie.Domain,
		Path:   cfg.Cookie.Path,
	}

	// Handlers
	userHandler := handlers.NewUserHandler(
		userService,
		logger,
		cookieSettings,
		cfg.JWT.AccessTokenDuration,
		cfg.JWT.RefreshTokenDuration,
	)

	// OAuth handler (nil-safe: only created if Google credentials configured)
	var oauthHandler *handlers.OAuthHandler
	if cfg.GoogleOAuth.ClientID != "" && cfg.GoogleOAuth.ClientSecret != "" {
		oauthHandler = handlers.NewOAuthHandler(
			userService,
			logger,
			&handlers.OAuthHandlerConfig{
				ClientID:             cfg.GoogleOAuth.ClientID,
				ClientSecret:         cfg.GoogleOAuth.ClientSecret,
				RedirectURL:          cfg.GoogleOAuth.RedirectURL,
				CookieSettings:       cookieSettings,
				AccessTokenDuration:  cfg.JWT.AccessTokenDuration,
				RefreshTokenDuration: cfg.JWT.RefreshTokenDuration,
			},
		)
	}

	signingKey := []byte(cfg.JWT.SigningKey)
	router := httpserver.NewRouter(userHandler, oauthHandler, nil, nil, signingKey, logger)
	server := httpserver.NewServer(cfg.HTTP, router, logger)

	return &App{
		cfg:    cfg,
		srv:    server,
		store:  store,
		logger: logger,
	}, nil
}

func (a *App) Run() {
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
		a.srv.Shutdown()
		select {
		case <-serverDone:
		case <-time.After(5 * time.Second):
			a.logger.Warn("server did not stop within timeout")
		}
	case <-serverDone:
		a.logger.Warn("http server stopped unexpectedly")
	}

	a.shutdown()
}

func (a *App) shutdown() {
	if a.store != nil {
		a.store.Close()
	}
	_ = a.logger.Sync()
	a.logger.Info("app shutdown complete")
}
