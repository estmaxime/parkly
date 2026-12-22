package app

import (
	"context"
	"fmt"
	"os"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/closer"
	"github.com/estmaxime/parkly/services/shared/httpserver"
	"github.com/estmaxime/parkly/services/shared/kafka"
	"github.com/estmaxime/parkly/services/shared/logger"
	"github.com/estmaxime/parkly/services/shared/observability"
	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	sharedconfig "github.com/estmaxime/parkly/services/shared/config"
	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"

	"github.com/estmaxime/parkly/services/find-parking/internal/api"
	"github.com/estmaxime/parkly/services/find-parking/internal/config"
	pgrepo "github.com/estmaxime/parkly/services/find-parking/internal/repository/postgres"
	"github.com/estmaxime/parkly/services/find-parking/internal/service"
	"github.com/estmaxime/parkly/services/find-parking/internal/transport/http/handler"
	"github.com/estmaxime/parkly/services/find-parking/internal/transport/http/server"
	eventhandler "github.com/estmaxime/parkly/services/find-parking/internal/transport/kafka/handler"
)

const (
	// serviceName is how Kafka, logs, traces and metrics know this service. It is also its consumer group.
	serviceName = "find-parking"

	shutdownTimeout = 20 * time.Second
)

// diContainer builds each dependency once, on first use. A dependency that
// can't be built ends the process: the service can't run without it.
type diContainer struct {
	cfg *config.Config

	closer *closer.Closer
	l      *zap.Logger

	db             *postgres.DB
	searchRepo     *pgrepo.SearchRepository
	serviceSigner  *auth.ServiceSigner
	bookingPayment *api.BookingPaymentClient
	searchService  *service.SearchService
	indexService   *service.IndexService
	consumer       *kafka.Consumer
	handler        *handler.Handler
	echo           *echo.Echo
	httpServer     *httpserver.Server
}

// newDIContainer loads the configuration at configPath and returns a container
// that has built nothing but the logger, the telemetry and the closer.
func newDIContainer(configPath string) (*diContainer, error) {
	cfg, err := sharedconfig.Load[config.Config](configPath)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	d := &diContainer{cfg: cfg} //nolint:exhaustruct // filled lazily by the getters

	d.l, err = logger.New(cfg.Observability.Log, serviceName, cfg.Observability.Environment)
	if err != nil {
		return nil, fmt.Errorf("build the logger: %w", err)
	}

	d.closer = closer.NewCloser(d.l, shutdownTimeout, syscall.SIGINT, syscall.SIGTERM)
	d.closer.Add(closer.NewCloseFn("logger", func(_ context.Context) error {
		_ = d.l.Sync() // fails on a console; nothing left to log it to

		return nil
	}))

	telemetry, err := observability.Setup(context.Background(), cfg.Observability, serviceName, d.l)
	if err != nil {
		return nil, fmt.Errorf("set up traces and metrics: %w", err)
	}

	// Closed after everything that records them.
	d.closer.Add(closer.NewCloseFn("telemetry", telemetry.Shutdown))

	return d, nil
}

func (d *diContainer) Logger() *zap.Logger {
	return d.l
}

func (d *diContainer) Closer() *closer.Closer {
	return d.closer
}

func (d *diContainer) DB(ctx context.Context) *postgres.DB {
	if d.db == nil {
		db, err := postgres.New(ctx, d.cfg.DB)
		if err != nil {
			d.Logger().Error("failed to connect to postgres", zap.Error(err))
			os.Exit(1)
		}

		d.db = db
		d.Closer().Add(closer.NewCloseFn("postgres", func(_ context.Context) error {
			db.Close()

			return nil
		}))
	}

	return d.db
}

func (d *diContainer) SearchRepository(ctx context.Context) *pgrepo.SearchRepository {
	if d.searchRepo == nil {
		d.searchRepo = pgrepo.NewSearchRepository(d.DB(ctx))
	}

	return d.searchRepo
}

// ServiceSigner proves to other services that a call comes from this one.
func (d *diContainer) ServiceSigner() *auth.ServiceSigner {
	if d.serviceSigner == nil {
		signer, err := auth.NewServiceSignerFromConfig(auth.ServiceFindParking, d.cfg.ServiceKey)
		if err != nil {
			d.Logger().Error("failed to load the service key", zap.Error(err))
			os.Exit(1)
		}

		d.serviceSigner = signer
	}

	return d.serviceSigner
}

// BookingPayment calls booking-payment over gRPC. Building it doesn't connect, so this
// service starts whether or not booking-payment is up.
func (d *diContainer) BookingPayment() *api.BookingPaymentClient {
	if d.bookingPayment == nil {
		conn, err := sharedgrpc.NewClient(d.cfg.BookingPayment, auth.ServiceBookingPayment, d.ServiceSigner())
		if err != nil {
			d.Logger().Error("failed to set up the booking-payment client", zap.Error(err))
			os.Exit(1)
		}

		d.bookingPayment = api.NewBookingPaymentClient(conn)
		d.Closer().Add(closer.NewCloseFn("booking-payment client", func(_ context.Context) error {
			return conn.Close()
		}))
	}

	return d.bookingPayment
}

func (d *diContainer) SearchService(ctx context.Context) *service.SearchService {
	if d.searchService == nil {
		d.searchService = service.NewSearchService(d.SearchRepository(ctx), d.BookingPayment(), d.Logger())
	}

	return d.searchService
}

func (d *diContainer) IndexService(ctx context.Context) *service.IndexService {
	if d.indexService == nil {
		d.indexService = service.NewIndexService(pgrepo.NewIndexRepository(d.DB(ctx)))
	}

	return d.indexService
}

// Consumer receives the events the index is built from. Building it doesn't connect, so this
// service starts whether or not Kafka is up. It closes its connections when it stops.
func (d *diContainer) Consumer(ctx context.Context) *kafka.Consumer {
	if d.consumer == nil {
		consumer, err := kafka.NewConsumer(d.cfg.Kafka, serviceName, d.Logger(),
			eventhandler.New(d.IndexService(ctx)).Subscriptions()...)
		if err != nil {
			d.Logger().Error("failed to set up the kafka consumer", zap.Error(err))
			os.Exit(1)
		}

		d.consumer = consumer
	}

	return d.consumer
}

func (d *diContainer) Handler(ctx context.Context) *handler.Handler {
	if d.handler == nil {
		d.handler = handler.New(d.SearchService(ctx))
	}

	return d.handler
}

func (d *diContainer) Echo(ctx context.Context) *echo.Echo {
	if d.echo == nil {
		e, err := server.New(d.cfg.HTTP, d.Logger(), d.Handler(ctx),
			httpserver.Check{Name: "postgres", Run: d.DB(ctx).Pool.Ping})
		if err != nil {
			d.Logger().Error("failed to build http server", zap.Error(err))
			os.Exit(1)
		}

		d.echo = e
	}

	return d.echo
}

func (d *diContainer) HTTPServer(ctx context.Context) *httpserver.Server {
	if d.httpServer == nil {
		srv := httpserver.NewServer(d.cfg.HTTP, d.Echo(ctx))

		d.httpServer = srv
		d.Closer().Add(closer.NewCloseFn("http server", srv.Shutdown))
	}

	return d.httpServer
}
