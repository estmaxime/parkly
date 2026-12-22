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
	"github.com/estmaxime/parkly/services/shared/storage/s3"

	sharedconfig "github.com/estmaxime/parkly/services/shared/config"
	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"

	"github.com/estmaxime/parkly/services/parking-operation/internal/api"
	"github.com/estmaxime/parkly/services/parking-operation/internal/config"
	"github.com/estmaxime/parkly/services/parking-operation/internal/events"
	pgrepo "github.com/estmaxime/parkly/services/parking-operation/internal/repository/postgres"
	rdsrepo "github.com/estmaxime/parkly/services/parking-operation/internal/repository/redis"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service"
	"github.com/estmaxime/parkly/services/parking-operation/internal/storage/objects"
	grpchandler "github.com/estmaxime/parkly/services/parking-operation/internal/transport/grpc/handler"
	grpcserver "github.com/estmaxime/parkly/services/parking-operation/internal/transport/grpc/server"
	"github.com/estmaxime/parkly/services/parking-operation/internal/transport/http/handler"
	"github.com/estmaxime/parkly/services/parking-operation/internal/transport/http/server"
	eventhandler "github.com/estmaxime/parkly/services/parking-operation/internal/transport/kafka/handler"
)

const (
	// serviceName is how Kafka, logs, traces and metrics know this service. It is also its consumer group.
	serviceName = "parking-operation"

	shutdownTimeout   = 20 * time.Second
	s3CheckTimeout    = 5 * time.Second
	objectReadTimeout = 30 * time.Second
	redisCloseTimeout = 5 * time.Second
)

// diContainer builds each dependency once, on first use. A dependency that
// can't be built ends the process: the service can't run without it.
type diContainer struct {
	cfg *config.Config

	closer *closer.Closer
	l      *zap.Logger

	db       *postgres.DB
	redis    *redis.Client
	s3Client *s3.S3Client
	objects  *objects.Reader

	parkingRepo  *pgrepo.ParkingRepository
	photoRepo    *pgrepo.ParkingPhotoRepo
	reviewRepo   *pgrepo.ReviewRepository
	parkingCache *rdsrepo.ParkingRepository
	photoCache   *rdsrepo.ParkingPhotoRepository
	reviewCache  *rdsrepo.ReviewRepository

	parkingService *service.ParkingService
	photoService   *service.ParkingPhotoService
	reviewService  *service.ReviewService

	serviceSigner   *auth.ServiceSigner
	serviceVerifier *auth.ServiceVerifier
	bookingPayment  *api.BookingPaymentClient
	users           *api.UserClient

	publisher   *events.Publisher
	producer    *kafka.Producer
	outboxRelay *outbox.Relay
	consumer    *kafka.Consumer

	verifier   *auth.Verifier
	handler    *handler.Handler
	echo       *echo.Echo
	httpServer *httpserver.Server
	grpcServer *sharedgrpc.Server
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
		d.Closer().Add(closer.NewCloseFn("redis", func(ctx context.Context) error {
			ctx, cancel := context.WithTimeout(ctx, redisCloseTimeout)
			defer cancel()

			return client.Close(ctx)
		}))
	}

	return d.redis
}

// S3 returns the photo bucket's client. A bucket that can't be reached at
// start is logged, not fatal: only the photo operations need it.
func (d *diContainer) S3(ctx context.Context) *s3.S3Client {
	if d.s3Client == nil {
		client, err := s3.NewClient(ctx, &d.cfg.S3)
		if err != nil {
			d.Logger().Error("failed to set up the photo bucket client", zap.Error(err))
			os.Exit(1)
		}

		d.s3Client = client

		checkCtx, cancel := context.WithTimeout(ctx, s3CheckTimeout)
		defer cancel()

		if err := d.s3Client.TestConnection(checkCtx); err != nil {
			d.Logger().Warn("photo bucket unreachable; photo operations will fail", zap.Error(err))
		}
	}

	return d.s3Client
}

// Objects reads photos back from the bucket, which the shared S3 client can't do.
func (d *diContainer) Objects(ctx context.Context) *objects.Reader {
	if d.objects == nil {
		d.objects = objects.NewReader(d.S3(ctx), &http.Client{
			Transport: observability.ExternalTransport(nil),
			Timeout:   objectReadTimeout,
		})
	}

	return d.objects
}

func (d *diContainer) ParkingRepository(ctx context.Context) *pgrepo.ParkingRepository {
	if d.parkingRepo == nil {
		d.parkingRepo = pgrepo.NewParkingRepository(d.DB(ctx))
	}

	return d.parkingRepo
}

func (d *diContainer) PhotoRepository(ctx context.Context) *pgrepo.ParkingPhotoRepo {
	if d.photoRepo == nil {
		d.photoRepo = pgrepo.NewParkingPhotoRepository(d.DB(ctx))
	}

	return d.photoRepo
}

func (d *diContainer) ReviewRepository(ctx context.Context) *pgrepo.ReviewRepository {
	if d.reviewRepo == nil {
		d.reviewRepo = pgrepo.NewReviewRepository(d.DB(ctx))
	}

	return d.reviewRepo
}

func (d *diContainer) ParkingCache(ctx context.Context) *rdsrepo.ParkingRepository {
	if d.parkingCache == nil {
		d.parkingCache = rdsrepo.NewParkingRepository(d.Redis(ctx))
	}

	return d.parkingCache
}

func (d *diContainer) PhotoCache(ctx context.Context) *rdsrepo.ParkingPhotoRepository {
	if d.photoCache == nil {
		d.photoCache = rdsrepo.NewParkingPhotoRepository(d.Redis(ctx))
	}

	return d.photoCache
}

func (d *diContainer) ReviewCache(ctx context.Context) *rdsrepo.ReviewRepository {
	if d.reviewCache == nil {
		d.reviewCache = rdsrepo.NewReviewRepository(d.Redis(ctx))
	}

	return d.reviewCache
}

// ServiceSigner proves to other services that a call comes from this one.
func (d *diContainer) ServiceSigner() *auth.ServiceSigner {
	if d.serviceSigner == nil {
		signer, err := auth.NewServiceSignerFromConfig(auth.ServiceParkingOperation, d.cfg.ServiceKey)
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
		verifier, err := auth.NewServiceVerifierFromConfig(auth.ServiceParkingOperation, d.cfg.ServiceCallers)
		if err != nil {
			d.Logger().Error("failed to load the calling services' keys", zap.Error(err))
			os.Exit(1)
		}

		d.serviceVerifier = verifier
	}

	return d.serviceVerifier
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

// UserService calls the user service over gRPC. Building it doesn't connect, so this
// service starts whether or not the user service is up.
func (d *diContainer) UserService() *api.UserClient {
	if d.users == nil {
		conn, err := sharedgrpc.NewClient(d.cfg.UserService, auth.ServiceUser, d.ServiceSigner())
		if err != nil {
			d.Logger().Error("failed to set up the user service client", zap.Error(err))
			os.Exit(1)
		}

		d.users = api.NewUserClient(conn)
		d.Closer().Add(closer.NewCloseFn("user service client", func(_ context.Context) error {
			return conn.Close()
		}))
	}

	return d.users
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
			eventhandler.New(d.ParkingService(ctx)).Subscriptions()...)
		if err != nil {
			d.Logger().Error("failed to set up the kafka consumer", zap.Error(err))
			os.Exit(1)
		}

		d.consumer = consumer
	}

	return d.consumer
}

func (d *diContainer) ParkingService(ctx context.Context) *service.ParkingService {
	if d.parkingService == nil {
		d.parkingService = service.NewParkingService(d.DB(ctx), d.Events(ctx),
			d.ParkingRepository(ctx), d.ParkingCache(ctx), d.PhotoRepository(ctx), d.BookingPayment(), d.UserService())
	}

	return d.parkingService
}

func (d *diContainer) PhotoService(ctx context.Context) *service.ParkingPhotoService {
	if d.photoService == nil {
		d.photoService = service.NewParkingPhotoService(d.DB(ctx), d.Events(ctx),
			d.PhotoRepository(ctx), d.PhotoCache(ctx), d.S3(ctx), d.Objects(ctx), d.ParkingRepository(ctx))
	}

	return d.photoService
}

func (d *diContainer) ReviewService(ctx context.Context) *service.ReviewService {
	if d.reviewService == nil {
		d.reviewService = service.NewReviewService(d.DB(ctx), d.Events(ctx),
			d.ReviewRepository(ctx), d.ReviewCache(ctx), d.ParkingCache(ctx), d.ParkingRepository(ctx))
	}

	return d.reviewService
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
		d.handler = handler.New(d.ParkingService(ctx), d.PhotoService(ctx), d.ReviewService(ctx))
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
		srv, err := grpcserver.New(d.cfg.GRPC, d.Logger(), d.ServiceVerifier(), grpchandler.New(d.ParkingService(ctx)))
		if err != nil {
			d.Logger().Error("failed to build grpc server", zap.Error(err))
			os.Exit(1)
		}

		d.grpcServer = srv
		d.Closer().Add(closer.NewCloseFn("grpc server", srv.Shutdown))
	}

	return d.grpcServer
}
