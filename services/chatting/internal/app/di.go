package app

import (
	"context"
	"fmt"
	"os"
	"syscall"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/closer"
	"github.com/estmaxime/parkly/services/shared/httpserver"
	"github.com/estmaxime/parkly/services/shared/kafka"
	"github.com/estmaxime/parkly/services/shared/logger"
	"github.com/estmaxime/parkly/services/shared/observability"
	"github.com/estmaxime/parkly/services/shared/outbox"
	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	sharedconfig "github.com/estmaxime/parkly/services/shared/config"
	sharedgrpc "github.com/estmaxime/parkly/services/shared/grpc"

	apispec "github.com/estmaxime/parkly/services/chatting/api"
	"github.com/estmaxime/parkly/services/chatting/internal/api"
	"github.com/estmaxime/parkly/services/chatting/internal/config"
	"github.com/estmaxime/parkly/services/chatting/internal/events"
	pgrepo "github.com/estmaxime/parkly/services/chatting/internal/repository/postgres"
	"github.com/estmaxime/parkly/services/chatting/internal/service"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/http/handler"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/http/server"
	eventhandler "github.com/estmaxime/parkly/services/chatting/internal/transport/kafka/handler"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/ws/calls"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/ws/chat"
)

const (
	// serviceName is how Kafka, logs, traces and metrics know this service. It is also its consumer group.
	serviceName = "chatting"

	shutdownTimeout = 20 * time.Second
)

// diContainer builds each dependency once, on first use. A dependency that
// can't be built ends the process: the service can't run without it.
type diContainer struct {
	cfg *config.Config

	closer *closer.Closer
	l      *zap.Logger

	spec                *openapi3.T
	db                  *postgres.DB
	conversationRepo    *pgrepo.ConversationRepository
	messageRepo         *pgrepo.MessageRepository
	serviceSigner       *auth.ServiceSigner
	userService         *api.UserClient
	conversationService *service.ConversationService
	messageService      *service.MessageService
	chatServer          *chat.Server
	callServer          *calls.Server
	producer            *kafka.Producer
	outboxRelay         *outbox.Relay
	consumer            *kafka.Consumer
	verifier            *auth.Verifier
	handler             *handler.Handler
	echo                *echo.Echo
	httpServer          *httpserver.Server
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

func (d *diContainer) Spec() *openapi3.T {
	if d.spec == nil {
		spec, err := apispec.Spec()
		if err != nil {
			d.Logger().Error("failed to load api spec", zap.Error(err))
			os.Exit(1)
		}

		d.spec = spec
	}

	return d.spec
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
			eventhandler.New(d.ConversationService(ctx)).Subscriptions()...)
		if err != nil {
			d.Logger().Error("failed to set up the kafka consumer", zap.Error(err))
			os.Exit(1)
		}

		d.consumer = consumer
	}

	return d.consumer
}

func (d *diContainer) ConversationRepository(ctx context.Context) *pgrepo.ConversationRepository {
	if d.conversationRepo == nil {
		d.conversationRepo = pgrepo.NewConversationRepository(d.DB(ctx))
	}

	return d.conversationRepo
}

func (d *diContainer) MessageRepository(ctx context.Context) *pgrepo.MessageRepository {
	if d.messageRepo == nil {
		d.messageRepo = pgrepo.NewMessageRepository(d.DB(ctx))
	}

	return d.messageRepo
}

// ServiceSigner proves to other services that a call comes from this one.
func (d *diContainer) ServiceSigner() *auth.ServiceSigner {
	if d.serviceSigner == nil {
		signer, err := auth.NewServiceSignerFromConfig(auth.ServiceChatting, d.cfg.ServiceKey)
		if err != nil {
			d.Logger().Error("failed to load the service key", zap.Error(err))
			os.Exit(1)
		}

		d.serviceSigner = signer
	}

	return d.serviceSigner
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

func (d *diContainer) ConversationService(ctx context.Context) *service.ConversationService {
	if d.conversationService == nil {
		d.conversationService = service.NewConversationService(d.ConversationRepository(ctx), d.UserService())
	}

	return d.conversationService
}

func (d *diContainer) MessageService(ctx context.Context) *service.MessageService {
	if d.messageService == nil {
		d.messageService = service.NewMessageService(
			d.DB(ctx), d.MessageRepository(ctx), d.ConversationService(ctx),
			events.NewPublisher(outbox.NewStore(d.DB(ctx))))
	}

	return d.messageService
}

func (d *diContainer) ChatServer(ctx context.Context) *chat.Server {
	if d.chatServer == nil {
		srv, err := chat.NewServer(d.Logger(), d.Spec(), d.ConversationService(ctx), d.MessageService(ctx))
		if err != nil {
			d.Logger().Error("failed to build chat socket server", zap.Error(err))
			os.Exit(1)
		}

		d.chatServer = srv
	}

	return d.chatServer
}

func (d *diContainer) CallServer(ctx context.Context) *calls.Server {
	if d.callServer == nil {
		srv, err := calls.NewServer(d.Logger(), d.Spec(), d.ConversationService(ctx), d.UserService())
		if err != nil {
			d.Logger().Error("failed to build call socket server", zap.Error(err))
			os.Exit(1)
		}

		d.callServer = srv
	}

	return d.callServer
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
		d.handler = handler.New(d.ConversationService(ctx), d.MessageService(ctx), d.ChatServer(ctx), d.cfg.TURN)
	}

	return d.handler
}

func (d *diContainer) Echo(ctx context.Context) *echo.Echo {
	if d.echo == nil {
		e, err := server.New(d.cfg.HTTP, d.Logger(), d.Verifier(), d.Handler(ctx), server.Sockets{
			Chat:  d.ChatServer(ctx).Handle,
			Calls: d.CallServer(ctx).Handle,
		}, httpserver.Check{Name: "postgres", Run: d.DB(ctx).Pool.Ping})
		if err != nil {
			d.Logger().Error("failed to build http server", zap.Error(err))
			os.Exit(1)
		}

		d.echo = e
	}

	return d.echo
}

// HTTPServer returns the server. Closing runs in reverse: the HTTP server
// stops taking requests, then the open sockets close, then the database and
// the logger.
func (d *diContainer) HTTPServer(ctx context.Context) *httpserver.Server {
	if d.httpServer == nil {
		e := d.Echo(ctx)
		chatServer, callServer := d.ChatServer(ctx), d.CallServer(ctx)

		d.Closer().Add(closer.NewCloseFn("call sockets", callServer.Shutdown))
		d.Closer().Add(closer.NewCloseFn("chat sockets", chatServer.Shutdown))

		srv := httpserver.NewServer(d.cfg.HTTP, e)

		d.httpServer = srv
		d.Closer().Add(closer.NewCloseFn("http server", srv.Shutdown))
	}

	return d.httpServer
}
