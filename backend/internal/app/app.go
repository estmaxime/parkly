package app

import (
	"context"
	"errors"
	"fmt"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler"
	"github.com/PureTeamLead/parkly/pkg/closer"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/config"
	httpserver "github.com/PureTeamLead/parkly/internal/transport/http-server"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/ws"
	"github.com/PureTeamLead/parkly/pkg/validation"
	"go.uber.org/zap"
)

const (
	shutdownTimeout = 20 * time.Second

	adminFirstName = "Parkly"
	adminLastName  = "Admin"
)

type App struct {
	di         *diContainer
	httpServer *httpserver.Server
	wsServer   *ws.Server
	l          *zap.Logger
}

// @title Parkly API
// @version 1.0
// @description Stable mobile-facing API routes for Parkly.
// @BasePath /api
//
// @tag.name Auth
// @tag.description Cookie-based authentication endpoints.
//
// @tag.name OAuth
// @tag.description Google OAuth login flow endpoints.
//
// @tag.name Users
// @tag.description User profile, avatar, and admin user-management endpoints.
//
// @tag.name Bookings
// @tag.description Booking creation, listing, lifecycle, and admin booking endpoints.
//
// @tag.name Reviews
// @tag.description Review creation, lookup, and deletion endpoints.
//
// @tag.name ParkingPhotos
// @tag.description Parking photo upload, management, ordering, and download endpoints.
//
// @tag.name Payments
// @tag.description Payment creation, lookup, and Stripe webhook endpoints.
//
// @tag.name Chat
// @tag.description Conversation, inbox, messaging, and websocket chat endpoints.
//
// @tag.name Parkings
// @tag.description Public parking explore and owner parking management endpoints.
//
// @securityDefinitions.apikey parkly_access
// @in cookie
// @name parkly_access
func New(configPath string) *App {
	ctx := context.Background()
	v, err := validation.NewValidator()
	if err != nil {
		log.Println("Failed to create validator:", err)
		os.Exit(1)
	}

	cfg, err := config.Load(configPath, v)
	if err != nil {
		log.Println("failed to load config:", err)
		os.Exit(1)
	}

	a := &App{
		di: newDIContainer(cfg),
	}

	a.initDeps(ctx)
	return a
}

func (a *App) initDeps(ctx context.Context) {
	a.httpServer = a.di.HTTPServer(ctx)
	a.wsServer = a.di.WSServer()
	a.l = a.di.Logger()
}

func (a *App) Run() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	a.l.Info(
		"starting http server",
		zap.String("host", a.di.cfg.HTTP.Host),
		zap.String("port", a.di.cfg.HTTP.Port),
	)

	go func() {
		if err := a.httpServer.Run(); err != nil {
			a.l.Error("http server error", zap.Error(err))
		}
	}()

	a.l.Info("ws server ready")

	<-ctx.Done()
	a.l.Info("shutdown signal received, shutting down gracefully...")

	stop() // double killing process

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	a.shutdown(shutdownCtx)
}

func (a *App) shutdown(ctx context.Context) {
	if a.wsServer != nil {
		a.wsServer.Stop()
	}

	if a.httpServer != nil {
		a.httpServer.Shutdown()
	}

	if err := closer.CloseAll(ctx); err != nil {
		a.l.Error("error during shutdown", zap.Error(err))
	}

	a.l.Info("app shutdown complete")
}

func registerAdmin(userSvc handler.UserService, userRepo application.UserRepository, cfg *config.Config, l *zap.Logger) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	_, err := userRepo.GetByEmail(ctx, cfg.Admin.Email)
	if err == nil {
		return nil
	}

	_, err = userSvc.Register(ctx, adminFirstName, adminLastName,
		cfg.Admin.Password, cfg.Admin.Email, string(entity.AdminRole), cfg.Admin.DeviceID)
	if err != nil {
		var appError *errs.AppError
		if errors.As(err, &appError) {
			l.Error("failed to register admin user", zap.Error(appError.ServiceErr))
		}
		return fmt.Errorf("register admin user: %w", err)
	}
	l.Info("admin user registered successfully")
	return nil
}
