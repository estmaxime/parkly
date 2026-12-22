// Package app wires the user service together and runs it until SIGINT or
// SIGTERM.
package app

import (
	"context"
	"fmt"

	"go.uber.org/zap"
)

// App is the running user service.
type App struct {
	di *diContainer
}

// New loads the configuration at configPath, builds every dependency and
// creates the admin account if it doesn't exist.
func New(configPath string) (*App, error) {
	di, err := newDIContainer(configPath)
	if err != nil {
		return nil, fmt.Errorf("start user service: %w", err)
	}

	ctx := context.Background()

	a := &App{di: di}
	a.di.GRPCServer(ctx)
	a.di.HTTPServer(ctx)

	admin := a.di.cfg.Admin
	if err := a.di.UserService(ctx).EnsureAdmin(ctx, admin.Email, admin.Password); err != nil {
		a.di.Closer().CloseAll(ctx)

		return nil, fmt.Errorf("start user service: %w", err)
	}

	return a, nil
}

// Run serves HTTP and gRPC, and sends events to Kafka, until a signal or a server failure,
// then closes everything within the shutdown timeout.
func (a *App) Run() {
	l, c := a.di.Logger(), a.di.Closer()

	c.RunJob("outbox relay", a.di.OutboxRelay(context.Background()).Run)

	go func() {
		l.Info("starting http server",
			zap.String("host", a.di.cfg.HTTP.Host), zap.String("port", a.di.cfg.HTTP.Port))

		if err := a.di.HTTPServer(context.Background()).Run(); err != nil {
			l.Error("http server stopped", zap.Error(err))
			c.Signal()
		}
	}()

	go func() {
		l.Info("starting grpc server",
			zap.String("host", a.di.cfg.GRPC.Host), zap.String("port", a.di.cfg.GRPC.Port))

		if err := a.di.GRPCServer(context.Background()).Run(); err != nil {
			l.Error("grpc server stopped", zap.Error(err))
			c.Signal()
		}
	}()

	c.Wait()
	l.Info("user service stopped")
}
