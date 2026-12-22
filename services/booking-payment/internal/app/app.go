// Package app wires the booking-payment service together and runs it until
// SIGINT or SIGTERM.
package app

import (
	"context"
	"fmt"

	"go.uber.org/zap"
)

// App is the running booking-payment service.
type App struct {
	di *diContainer
}

// New loads the configuration at configPath and builds every dependency.
func New(configPath string) (*App, error) {
	di, err := newDIContainer(configPath)
	if err != nil {
		return nil, fmt.Errorf("start booking-payment service: %w", err)
	}

	a := &App{di: di}
	ctx := context.Background()
	a.di.GRPCServer(ctx)
	a.di.HTTPServer(ctx)

	return a, nil
}

// Run serves HTTP and gRPC, sends and receives events, and runs the booking reminder and the refund
// job, until a signal or a server failure, then closes everything within the shutdown timeout.
func (a *App) Run() {
	l, c := a.di.Logger(), a.di.Closer()

	c.RunJob("outbox relay", a.di.OutboxRelay(context.Background()).Run)
	c.RunJob("kafka consumer", a.di.Consumer(context.Background()).Run)
	c.RunJob("refund job", a.di.RefundJob(context.Background()).Run)
	a.runReminder()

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
	l.Info("booking-payment service stopped")
}

// runReminder starts the booking reminder job, unless it is disabled.
func (a *App) runReminder() {
	if !a.di.cfg.BookingReminder.Enabled {
		a.di.Logger().Info("booking review reminder job disabled")

		return
	}

	a.di.Closer().RunJob("booking reminder", a.di.BookingReminderJob(context.Background()).Run)
}
