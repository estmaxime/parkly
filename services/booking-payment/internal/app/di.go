package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/cache/redis"
	"github.com/estmaxime/parkly/services/shared/closer"
	"github.com/estmaxime/parkly/services/shared/httpserver"
	"github.com/estmaxime/parkly/services/shared/kafka"
	"github.com/estmaxime/parkly/services/shared/logger"
	"github.com/estmaxime/parkly/services/shared/observability"
	"github.com/estmaxime/parkly/services/shared/outbox"
	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	sharedconfig "github.com/estmaxime/parkly/services/shared/config"
	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"

	"github.com/estmaxime/parkly/services/booking-payment/internal/api"
	"github.com/estmaxime/parkly/services/booking-payment/internal/config"
	"github.com/estmaxime/parkly/services/booking-payment/internal/events"
	"github.com/estmaxime/parkly/services/booking-payment/internal/payment/stripe"
	pgrepo "github.com/estmaxime/parkly/services/booking-payment/internal/repository/postgres"
	redisrepo "github.com/estmaxime/parkly/services/booking-payment/internal/repository/redis"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service"
	grpchandler "github.com/estmaxime/parkly/services/booking-payment/internal/transport/grpc/handler"
	grpcserver "github.com/estmaxime/parkly/services/booking-payment/internal/transport/grpc/server"
	"github.com/estmaxime/parkly/services/booking-payment/internal/transport/http/handler"
	"github.com/estmaxime/parkly/services/booking-payment/internal/transport/http/server"
	eventhandler "github.com/estmaxime/parkly/services/booking-payment/internal/transport/kafka/handler"
)

const (
	// serviceName is how Kafka, logs, traces and metrics know this service. It is also its consumer group.
	serviceName = "booking-payment"

	shutdownTimeout = 20 * time.Second
	// stripeTimeout bounds one try of a Stripe call. It is the Stripe library's own default, which the
	// refund job's grace period counts on.
	stripeTimeout = 80 * time.Second
	// refundCheckInterval is how often RefundJob looks for refunds and call-off events that are left.
	refundCheckInterval = 15 * time.Minute
)

// diContainer builds each dependency once, on first use. A dependency that
// can't be built ends the process: the service can't run without it.
type diContainer struct {
	cfg *config.Config

	closer *closer.Closer
	l      *zap.Logger

	db               *postgres.DB
	redis            *redis.Client
	publisher        *events.Publisher
	producer         *kafka.Producer
	outboxRelay      *outbox.Relay
	consumer         *kafka.Consumer
	bookingRepo      *pgrepo.BookingRepository
	paymentRepo      *pgrepo.PaymentRepository
	customerRepo     *pgrepo.StripeCustomerRepository
	bookingCache     *redisrepo.BookingRepository
	stripeClient     *stripe.Client
	parkingOperation *api.ParkingOperationClient
	userService      *api.UserClient
	bookingService   *service.BookingService
	activeBookings   *service.ActiveBookingService
	paymentService   *service.PaymentService
	verifier         *auth.Verifier
	serviceSigner    *auth.ServiceSigner
	serviceVerifier  *auth.ServiceVerifier
	handler          *handler.Handler
	echo             *echo.Echo
	httpServer       *httpserver.Server
	grpcServer       *sharedgrpc.Server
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

func (d *diContainer) Redis(ctx context.Context) *redis.Client {
	if d.redis == nil {
		client, err := redis.NewClient(ctx, &d.cfg.Redis)
		if err != nil {
			d.Logger().Error("failed to connect to redis", zap.Error(err))
			os.Exit(1)
		}

		d.redis = client
		d.Closer().Add(closer.NewCloseFn("redis", client.Close))
	}

	return d.redis
}

func (d *diContainer) BookingRepository(ctx context.Context) *pgrepo.BookingRepository {
	if d.bookingRepo == nil {
		d.bookingRepo = pgrepo.NewBookingRepository(d.DB(ctx))
	}

	return d.bookingRepo
}

func (d *diContainer) PaymentRepository(ctx context.Context) *pgrepo.PaymentRepository {
	if d.paymentRepo == nil {
		d.paymentRepo = pgrepo.NewPaymentRepository(d.DB(ctx))
	}

	return d.paymentRepo
}

func (d *diContainer) StripeCustomerRepository(ctx context.Context) *pgrepo.StripeCustomerRepository {
	if d.customerRepo == nil {
		d.customerRepo = pgrepo.NewStripeCustomerRepository(d.DB(ctx))
	}

	return d.customerRepo
}

func (d *diContainer) BookingCache(ctx context.Context) *redisrepo.BookingRepository {
	if d.bookingCache == nil {
		d.bookingCache = redisrepo.NewBookingRepository(d.Redis(ctx))
	}

	return d.bookingCache
}

func (d *diContainer) StripeClient() *stripe.Client {
	if d.stripeClient == nil {
		d.stripeClient = stripe.NewClient(&d.cfg.Stripe, &http.Client{
			Transport: observability.ExternalTransport(nil),
			Timeout:   stripeTimeout,
		})
	}

	return d.stripeClient
}

// ServiceSigner proves to other services that a call comes from this one.
func (d *diContainer) ServiceSigner() *auth.ServiceSigner {
	if d.serviceSigner == nil {
		signer, err := auth.NewServiceSignerFromConfig(auth.ServiceBookingPayment, d.cfg.ServiceKey)
		if err != nil {
			d.Logger().Error("failed to load the service key", zap.Error(err))
			os.Exit(1)
		}

		d.serviceSigner = signer
	}

	return d.serviceSigner
}

// ServiceVerifier checks which service is calling over gRPC.
func (d *diContainer) ServiceVerifier() *auth.ServiceVerifier {
	if d.serviceVerifier == nil {
		verifier, err := auth.NewServiceVerifierFromConfig(auth.ServiceBookingPayment, d.cfg.ServiceCallers)
		if err != nil {
			d.Logger().Error("failed to load the calling services' keys", zap.Error(err))
			os.Exit(1)
		}

		d.serviceVerifier = verifier
	}

	return d.serviceVerifier
}

// ParkingOperation calls parking-operation over gRPC. Building it doesn't connect, so this
// service starts whether or not parking-operation is up.
func (d *diContainer) ParkingOperation() *api.ParkingOperationClient {
	if d.parkingOperation == nil {
		conn, err := sharedgrpc.NewClient(d.cfg.ParkingOperation, auth.ServiceParkingOperation, d.ServiceSigner())
		if err != nil {
			d.Logger().Error("failed to set up the parking-operation client", zap.Error(err))
			os.Exit(1)
		}

		d.parkingOperation = api.NewParkingOperationClient(conn)
		d.Closer().Add(closer.NewCloseFn("parking-operation client", func(_ context.Context) error {
			return conn.Close()
		}))
	}

	return d.parkingOperation
}

// UserService calls the user service over gRPC. Building it doesn't connect, so this
// service starts whether or not the user service is up.
func (d *diContainer) UserService() *api.UserClient {
	if d.userService == nil {
		conn, err := sharedgrpc.NewClient(d.cfg.UserService, auth.ServiceUser, d.ServiceSigner())
		if err != nil {
			d.Logger().Error("failed to set up the user service client", zap.Error(err))
			os.Exit(1)
		}

		d.userService = api.NewUserClient(conn)
		d.Closer().Add(closer.NewCloseFn("user service client", func(_ context.Context) error {
			return conn.Close()
		}))
	}

	return d.userService
}

// Events saves what happened in the outbox, in the transaction it happened in.
func (d *diContainer) Events(ctx context.Context) *events.Publisher {
	if d.publisher == nil {
		d.publisher = events.NewPublisher(outbox.NewStore(d.DB(ctx)))
	}

	return d.publisher
}

// Producer sends to Kafka. Building it doesn't connect, so this service starts whether or
// not Kafka is up.
func (d *diContainer) Producer() *kafka.Producer {
	if d.producer == nil {
		producer, err := kafka.NewProducer(d.cfg.Kafka, serviceName, d.Logger())
		if err != nil {
			d.Logger().Error("failed to set up the kafka producer", zap.Error(err))
			os.Exit(1)
		}

		d.producer = producer
		d.Closer().Add(closer.NewCloseFn("kafka producer", func(_ context.Context) error {
			producer.Close()

			return nil
		}))
	}

	return d.producer
}

// OutboxRelay sends the events the service has saved to Kafka.
func (d *diContainer) OutboxRelay(ctx context.Context) *outbox.Relay {
	if d.outboxRelay == nil {
		d.outboxRelay = outbox.NewRelay(d.DB(ctx), d.Producer(), d.Logger())
	}

	return d.outboxRelay
}

// Consumer receives the other services' events. It closes its connections when it stops.
func (d *diContainer) Consumer(ctx context.Context) *kafka.Consumer {
	if d.consumer == nil {
		consumer, err := kafka.NewConsumer(d.cfg.Kafka, serviceName, d.Logger(),
			eventhandler.New(d.BookingService(ctx)).Subscriptions()...)
		if err != nil {
			d.Logger().Error("failed to set up the kafka consumer", zap.Error(err))
			os.Exit(1)
		}

		d.consumer = consumer
	}

	return d.consumer
}

func (d *diContainer) PaymentService(ctx context.Context) *service.PaymentService {
	if d.paymentService == nil {
		d.paymentService = service.NewPaymentService(
			d.DB(ctx), d.Events(ctx), d.StripeClient(), d.PaymentRepository(ctx), d.StripeCustomerRepository(ctx),
			d.UserService(), d.BookingRepository(ctx),
		)
	}

	return d.paymentService
}

func (d *diContainer) BookingService(ctx context.Context) *service.BookingService {
	if d.bookingService == nil {
		d.bookingService = service.NewBookingService(
			d.DB(ctx), d.Events(ctx), d.BookingRepository(ctx), d.BookingCache(ctx), d.ParkingOperation(), d.PaymentService(ctx),
		)
	}

	return d.bookingService
}

// ActiveBookings answers the other services over gRPC.
func (d *diContainer) ActiveBookings(ctx context.Context) *service.ActiveBookingService {
	if d.activeBookings == nil {
		d.activeBookings = service.NewActiveBookingService(d.BookingRepository(ctx))
	}

	return d.activeBookings
}

// BookingReminderJob builds the reminder job; app.go runs it.
func (d *diContainer) BookingReminderJob(ctx context.Context) *service.BookingReminderJob {
	return service.NewBookingReminderJob(
		d.DB(ctx), d.BookingRepository(ctx), d.Events(ctx), d.cfg.BookingReminder.CheckInterval, d.Logger(),
	)
}

// RefundJob builds the job that finishes called-off bookings; app.go runs it.
func (d *diContainer) RefundJob(ctx context.Context) *service.RefundJob {
	return service.NewRefundJob(d.BookingRepository(ctx), d.BookingService(ctx), refundCheckInterval, d.Logger())
}

func (d *diContainer) Verifier() *auth.Verifier {
	if d.verifier == nil {
		verifier, err := auth.NewVerifierFromConfig(d.cfg.Auth)
		if err != nil {
			d.Logger().Error("failed to load access token keys", zap.Error(err))
			os.Exit(1)
		}

		d.verifier = verifier
	}

	return d.verifier
}

func (d *diContainer) Handler(ctx context.Context) *handler.Handler {
	if d.handler == nil {
		d.handler = handler.New(d.BookingService(ctx), d.PaymentService(ctx))
	}

	return d.handler
}

func (d *diContainer) Echo(ctx context.Context) *echo.Echo {
	if d.echo == nil {
		e, err := server.New(d.cfg.HTTP, d.Logger(), d.Verifier(), d.Handler(ctx),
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

// GRPCServer serves other services. Closing runs in reverse, so it stops before
// the connections, database and cache its calls use.
func (d *diContainer) GRPCServer(ctx context.Context) *sharedgrpc.Server {
	if d.grpcServer == nil {
		srv, err := grpcserver.New(d.cfg.GRPC, d.Logger(), d.ServiceVerifier(), grpchandler.New(d.ActiveBookings(ctx)))
		if err != nil {
			d.Logger().Error("failed to build grpc server", zap.Error(err))
			os.Exit(1)
		}

		d.grpcServer = srv
		d.Closer().Add(closer.NewCloseFn("grpc server", srv.Shutdown))
	}

	return d.grpcServer
}
