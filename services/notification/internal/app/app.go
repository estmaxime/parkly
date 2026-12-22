// Package app wires the notification service together and runs it until
// SIGINT or SIGTERM.
package app

import (
	"context"
	"fmt"

	"go.uber.org/zap"
)

// App is the running notification service.
type App struct {
	di *diContainer
}

// New loads the configuration at configPath and builds every dependency.
func New(configPath string) (*App, error) {
	di, err := newDIContainer(configPath)
	if err != nil {
		return nil, fmt.Errorf("start notification service: %w", err)
	}

	a := &App{di: di}
	a.di.HTTPServer(context.Background())

	return a, nil
}

// Run serves HTTP and sends the pushes other services' events ask for, until a signal or a server failure, then closes everything
// within the shutdown timeout.
func (a *App) Run() {
	l, c := a.di.Logger(), a.di.Closer()

	c.RunJob("processed events cleanup", a.di.ProcessedEventsJob(context.Background()).Run)
	c.RunJob("kafka consumer", a.di.Consumer(context.Background()).Run)

	go func() {
		l.Info("starting http server",
			zap.String("host", a.di.cfg.HTTP.Host), zap.String("port", a.di.cfg.HTTP.Port))

		if err := a.di.HTTPServer(context.Background()).Run(); err != nil {
			l.Error("http server stopped", zap.Error(err))
			c.Signal()
		}
	}()

	c.Wait()
	l.Info("notification service stopped")
}
