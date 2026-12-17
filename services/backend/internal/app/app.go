package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/estmaxime/parkly/internal/application"
	"github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/config"
	"github.com/estmaxime/parkly/internal/domain/entity"
	httpserver "github.com/estmaxime/parkly/internal/transport/http-server"
	"github.com/estmaxime/parkly/internal/transport/http-server/handler"
	callsws "github.com/estmaxime/parkly/internal/transport/http-server/ws/calls"
	chatws "github.com/estmaxime/parkly/internal/transport/http-server/ws/chat"
	"github.com/estmaxime/parkly/pkg/closer"
	"github.com/estmaxime/parkly/pkg/validation"
	"go.uber.org/zap"
)

const (
	shutdownTimeout = 20 * time.Second

	adminFirstName = "Parkly"
	adminLastName  = "Admin"
)

type App struct {
	di            *diContainer
	httpServer    *httpserver.Server
	chatWSServer  *chatws.Server
	callsWSServer *callsws.Server
	l             *zap.Logger
	closer        *closer.Closer
}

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
	a.closer = a.di.Closer()
	return a
}

func (a *App) initDeps(ctx context.Context) {
	a.httpServer = a.di.HTTPServer(ctx)
	a.chatWSServer = a.di.ChatWSServer()
	a.callsWSServer = a.di.CallsWSServer(ctx)
	a.l = a.di.Logger()
}

func (a *App) Run() {
	a.l.Info(
		"starting http server",
		zap.String("host", a.di.cfg.HTTP.Host),
		zap.String("port", a.di.cfg.HTTP.Port),
	)

	go func() {
		if err := a.httpServer.Run(); err != nil {
			a.l.Error("http server error", zap.Error(err))
			a.closer.Signal()
		}
	}()

	if a.di.cfg.BookingReminder.Enabled {
		job := a.di.BookingReminderJob(context.Background())
		jobCtx, jobCancel := context.WithCancel(context.Background())
		jobDone := make(chan struct{})

		a.closer.Add(closer.NewCloseFn("Booking Reminder Job", func(ctx context.Context) error {
			jobCancel()
			select {
			case <-jobDone:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}))

		go func() {
			defer close(jobDone)
			job.Run(jobCtx)
		}()
	}

	a.closer.Wait()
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
