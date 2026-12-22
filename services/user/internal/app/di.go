package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"syscall"
	"time"

	"github.com/google/uuid"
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

	"github.com/estmaxime/parkly/services/user/internal/config"
	"github.com/estmaxime/parkly/services/user/internal/events"
	"github.com/estmaxime/parkly/services/user/internal/oauth"
	pgrepo "github.com/estmaxime/parkly/services/user/internal/repository/postgres"
	redisrepo "github.com/estmaxime/parkly/services/user/internal/repository/redis"
	"github.com/estmaxime/parkly/services/user/internal/service"
	"github.com/estmaxime/parkly/services/user/internal/storage/objects"
	grpchandler "github.com/estmaxime/parkly/services/user/internal/transport/grpc/handler"
	grpcserver "github.com/estmaxime/parkly/services/user/internal/transport/grpc/server"
	"github.com/estmaxime/parkly/services/user/internal/transport/http/handler"
	"github.com/estmaxime/parkly/services/user/internal/transport/http/server"
)

const (
	// serviceName is how Kafka, logs, traces and metrics know this service.
	serviceName = "user"

	shutdownTimeout = 20 * time.Second
	// objectReadTimeout bounds reading one avatar back from object storage.
	objectReadTimeout = 30 * time.Second
)

// diContainer builds each dependency once, on first use. A dependency that
// can't be built ends the process: the service can't run without it.
type diContainer struct {
	cfg *config.Config

	closer *closer.Closer
	l      *zap.Logger

	db              *postgres.DB
	redis           *redis.Client
	producer        *kafka.Producer
	outboxRelay     *outbox.Relay
	userRepo        *pgrepo.UserRepository
	sessionRepo     *pgrepo.SessionRepository
	oauthRepo       *pgrepo.OAuthProviderRepository
	userCache       *redisrepo.UserRepository
	avatars         *s3.S3Client
	avatarRead      *objects.Reader
	signer          *auth.Signer
	verifier        *auth.Verifier
	serviceVerifier *auth.ServiceVerifier
	userService     *service.UserService
	handler         *handler.Handler
	echo            *echo.Echo
	httpServer      *httpserver.Server
	grpcServer      *sharedgrpc.Server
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

func (d *diContainer) UserRepository(ctx context.Context) *pgrepo.UserRepository {
	if d.userRepo == nil {
		d.userRepo = pgrepo.NewUserRepository(d.DB(ctx))
	}

	return d.userRepo
}

func (d *diContainer) SessionRepository(ctx context.Context) *pgrepo.SessionRepository {
	if d.sessionRepo == nil {
		d.sessionRepo = pgrepo.NewSessionRepository(d.DB(ctx))
	}

	return d.sessionRepo
}

func (d *diContainer) OAuthProviderRepository(ctx context.Context) *pgrepo.OAuthProviderRepository {
	if d.oauthRepo == nil {
		d.oauthRepo = pgrepo.NewOAuthProviderRepository(d.DB(ctx))
	}

	return d.oauthRepo
}

func (d *diContainer) UserCache(ctx context.Context) *redisrepo.UserRepository {
	if d.userCache == nil {
		d.userCache = redisrepo.NewUserRepository(d.Redis(ctx))
	}

	return d.userCache
}

func (d *diContainer) Avatars(ctx context.Context) *s3.S3Client {
	if d.avatars == nil {
		client, err := s3.NewClient(ctx, &d.cfg.S3)
		if err != nil {
			d.Logger().Error("failed to set up object storage", zap.Error(err))
			os.Exit(1)
		}

		d.avatars = client
	}

	return d.avatars
}

func (d *diContainer) AvatarReader(ctx context.Context) *objects.Reader {
	if d.avatarRead == nil {
		d.avatarRead = objects.NewReader(d.Avatars(ctx), &http.Client{
			Transport: observability.ExternalTransport(nil),
			Timeout:   objectReadTimeout,
		})
	}

	return d.avatarRead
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

// Signer signs access tokens with the private key. It checks at startup that
// the verifier accepts what it signs, so a key that doesn't match
// auth.public_key_files fails here and not on every request.
func (d *diContainer) Signer() *auth.Signer {
	if d.signer == nil {
		signer, err := newSigner(d.cfg.Tokens, d.cfg.Auth.Issuer)
		if err != nil {
			d.Logger().Error("failed to load the access token signing key", zap.Error(err))
			os.Exit(1)
		}

		probe, err := signer.Sign(uuid.Nil, auth.RoleUser)
		if err != nil {
			d.Logger().Error("failed to sign a probe access token", zap.Error(err))
			os.Exit(1)
		}

		_, err = d.Verifier().Verify(probe)
		if err != nil {
			d.Logger().Error("failed to check the signing key against auth.public_key_files", zap.Error(err))
			os.Exit(1)
		}

		d.signer = signer
	}

	return d.signer
}

// ServiceVerifier checks which service is calling over gRPC.
func (d *diContainer) ServiceVerifier() *auth.ServiceVerifier {
	if d.serviceVerifier == nil {
		verifier, err := auth.NewServiceVerifierFromConfig(auth.ServiceUser, d.cfg.ServiceCallers)
		if err != nil {
			d.Logger().Error("failed to load the calling services' keys", zap.Error(err))
			os.Exit(1)
		}

		d.serviceVerifier = verifier
	}

	return d.serviceVerifier
}

func (d *diContainer) UserService(ctx context.Context) *service.UserService {
	if d.userService == nil {
		users := d.UserRepository(ctx)

		d.userService = service.NewUserService(service.Deps{
			Tx:              d.DB(ctx),
			Events:          events.NewPublisher(outbox.NewStore(d.DB(ctx))),
			Users:           users,
			Lister:          users,
			Sessions:        d.SessionRepository(ctx),
			OAuthProviders:  d.OAuthProviderRepository(ctx),
			Cache:           d.UserCache(ctx),
			Avatars:         d.Avatars(ctx),
			AvatarReader:    d.AvatarReader(ctx),
			Google:          oauth.NewGoogleVerifier(d.cfg.Google),
			Tokens:          d.Signer(),
			RefreshTokenTTL: d.cfg.Tokens.RefreshTTL,
			Logger:          d.Logger(),
		})
	}

	return d.userService
}

func (d *diContainer) Handler(ctx context.Context) *handler.Handler {
	if d.handler == nil {
		users := d.UserService(ctx)
		d.handler = handler.New(users, users, users, users)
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
		srv, err := grpcserver.New(d.cfg.GRPC, d.Logger(), d.ServiceVerifier(), grpchandler.New(d.UserService(ctx)))
		if err != nil {
			d.Logger().Error("failed to build grpc server", zap.Error(err))
			os.Exit(1)
		}

		d.grpcServer = srv
		d.Closer().Add(closer.NewCloseFn("grpc server", srv.Shutdown))
	}

	return d.grpcServer
}

// newSigner reads the private key file of cfg and returns its signer.
func newSigner(cfg config.TokensConfig, issuer string) (*auth.Signer, error) {
	data, err := os.ReadFile(cfg.PrivateKeyFile)
	if err != nil {
		return nil, fmt.Errorf("read private key: %w", err)
	}

	key, err := auth.ParsePrivateKeyPEM(data)
	if err != nil {
		return nil, fmt.Errorf("parse private key: %w", err)
	}

	signer, err := auth.NewSigner(cfg.KeyID, key, issuer, cfg.AccessTTL)
	if err != nil {
		return nil, fmt.Errorf("build signer: %w", err)
	}

	return signer, nil
}
