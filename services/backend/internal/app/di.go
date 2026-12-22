package app

import (
	"context"
	"os"
	"syscall"

	swaggerdocs "github.com/estmaxime/parkly/docs/swagger"
	"github.com/estmaxime/parkly/internal/application"
	"github.com/estmaxime/parkly/internal/config"
	postgresrepo "github.com/estmaxime/parkly/internal/infrastructure/repository/postgres"
	redisrepo "github.com/estmaxime/parkly/internal/infrastructure/repository/redis"
	http_server "github.com/estmaxime/parkly/internal/transport/http-server"
	"github.com/estmaxime/parkly/internal/transport/http-server/handler"
	callsws "github.com/estmaxime/parkly/internal/transport/http-server/ws/calls"
	chatws "github.com/estmaxime/parkly/internal/transport/http-server/ws/chat"
	"github.com/estmaxime/parkly/pkg/cache/redis"
	"github.com/estmaxime/parkly/pkg/closer"
	"github.com/estmaxime/parkly/pkg/logger"
	"github.com/estmaxime/parkly/pkg/payment/stripe"
	"github.com/estmaxime/parkly/pkg/push/expo"
	"github.com/estmaxime/parkly/pkg/storage/object/s3"
	"github.com/estmaxime/parkly/pkg/storage/postgres"
	"github.com/estmaxime/parkly/pkg/validation"
	"go.uber.org/zap"
)

type diContainer struct {
	// config
	cfg *config.Config

	// log
	l *zap.Logger

	// shutdown
	closer *closer.Closer

	// infra
	db     *postgres.DB
	cache  *redis.Client
	s3     *s3.S3Client
	stripe *stripe.Client
	v      *validation.Validation

	// Repositories
	oauthRepo        *postgresrepo.OAuthProviderRepository
	sessionRepo      *postgresrepo.RefreshTokenRepository
	userRepo         *postgresrepo.UserRepository
	parkingRepo      *postgresrepo.ParkingRepository
	parkingPhotoRepo *postgresrepo.ParkingPhotoRepo
	reviewRepo       *postgresrepo.ReviewRepository
	messageRepo      *postgresrepo.MessageRepository
	conversationRepo *postgresrepo.ConversationRepository
	pushTokenRepo    *postgresrepo.PushTokenRepository
	bookingRepo      *postgresrepo.BookingRepository
	paymentRepo      *postgresrepo.PaymentRepository

	// Redis Repositories
	userCache         *redisrepo.UserRepository
	parkingCache      *redisrepo.ParkingRepository
	parkingPhotoCache *redisrepo.ParkingPhotoRepository
	bookingCache      *redisrepo.BookingRepository
	conversationCache *redisrepo.ConversationRepository
	messageCache      *redisrepo.MessageRepository
	reviewCache       *redisrepo.ReviewRepository

	// Services
	userService         *application.UserService
	parkingService      *application.ParkingService
	parkingPhotoService *application.ParkingPhotoService
	bookingService      *application.BookingService
	paymentService      *application.PaymentService
	reviewService       *application.ReviewService
	messageService      *application.MessageService
	convService         *application.ConversationService
	notificationService *application.NotificationService
	expoPushClient      *expo.Client
	bookingReminderJob  *application.BookingReminderJob

	// API
	userHandler         *handler.UserHandler
	parkingHandler      *handler.ParkingHandler
	bookingHandler      *handler.BookingHandler
	paymentHandler      *handler.PaymentHandler
	reviewHandler       *handler.ReviewHandler
	parkingPhotoHandler *handler.ParkingPhotoHandler
	oauthHandler        *handler.OAuthHandler
	chatHandler         *handler.ChatHandler
	notificationHandler *handler.NotificationHandler

	// Servers
	httpServer    *http_server.Server
	chatWSServer  *chatws.Server
	callsWSServer *callsws.Server
}

func newDIContainer(cfg *config.Config) *diContainer {
	d := &diContainer{cfg: cfg}
	d.Logger()
	return d
}

func (d *diContainer) Config() *config.Config {
	return d.cfg
}

func (d *diContainer) Closer() *closer.Closer {
	if d.closer == nil {
		d.closer = closer.NewCloser(shutdownTimeout, syscall.SIGINT, syscall.SIGTERM)
	}

	return d.closer
}

func (d *diContainer) Logger() *zap.Logger {
	if d.l == nil {
		d.l = logger.InitLogger()

		d.Closer().Add(closer.NewCloseFn("Logger", func(_ context.Context) error {
			return d.l.Sync()
		}))
	}

	return d.l
}

func (d *diContainer) DB(ctx context.Context) *postgres.DB {
	if d.db == nil {
		store, err := postgres.New(ctx, d.cfg.DB)
		if err != nil {
			d.l.Error("failed to initialize postgres storage", zap.Error(err))
			os.Exit(1)
		}

		d.Closer().Add(closer.NewCloseFn("Postgres DB", func(_ context.Context) error {
			store.Close()
			return nil
		}))

		d.db = store
	}

	return d.db
}

func (d *diContainer) SetupTracer(ctx context.Context) {

}

func (d *diContainer) Cache() *redis.Client {
	if d.cache == nil {
		c, err := redis.NewClient(context.Background(), &d.cfg.RedisConfig)
		if err != nil {
			d.l.Error("failed to initialize redis client", zap.Error(err))
			os.Exit(1)
		}

		d.Closer().Add(closer.NewCloseFn("Redis", func(ctx context.Context) error {
			return c.Close(ctx)
		}))

		d.cache = c
	}

	return d.cache
}

func (d *diContainer) S3() *s3.S3Client {
	if d.s3 == nil {
		s3Client, err := s3.NewClient(context.Background(), &d.cfg.S3)
		if err != nil {
			d.l.Error("failed to initialize s3 client", zap.Error(err))
			os.Exit(1)
		}

		d.s3 = s3Client
	}

	return d.s3
}

func (d *diContainer) Stripe() *stripe.Client {
	if d.stripe == nil {
		d.stripe = stripe.NewClient(context.Background(), &d.cfg.Stripe)
	}

	return d.stripe
}

func (d *diContainer) Validator() *validation.Validation {
	if d.v == nil {
		v, err := validation.NewValidator()
		if err != nil {
			d.l.Error("failed to initialize validator", zap.Error(err))
			os.Exit(1)
		}
		d.v = v
	}

	return d.v
}

func (d *diContainer) UserCache() *redisrepo.UserRepository {
	if d.userCache == nil {
		d.userCache = redisrepo.NewUserRepository(d.Cache())
	}

	return d.userCache
}

func (d *diContainer) ParkingCache() *redisrepo.ParkingRepository {
	if d.parkingCache == nil {
		d.parkingCache = redisrepo.NewParkingRepository(d.Cache())
	}

	return d.parkingCache
}

func (d *diContainer) ParkingPhotoCache() *redisrepo.ParkingPhotoRepository {
	if d.parkingPhotoCache == nil {
		d.parkingPhotoCache = redisrepo.NewParkingPhotoRepository(d.Cache())
	}

	return d.parkingPhotoCache
}

func (d *diContainer) ReviewCache() *redisrepo.ReviewRepository {
	if d.reviewCache == nil {
		d.reviewCache = redisrepo.NewReviewRepository(d.Cache())
	}

	return d.reviewCache
}

func (d *diContainer) BookingCache() *redisrepo.BookingRepository {
	if d.bookingCache == nil {
		d.bookingCache = redisrepo.NewBookingRepository(d.Cache())
	}

	return d.bookingCache
}

func (d *diContainer) ConversationCache() *redisrepo.ConversationRepository {
	if d.conversationCache == nil {
		d.conversationCache = redisrepo.NewConversationRepository(d.Cache())
	}

	return d.conversationCache
}

func (d *diContainer) MessageCache() *redisrepo.MessageRepository {
	if d.messageCache == nil {
		d.messageCache = redisrepo.NewMessageRepository(d.Cache())
	}

	return d.messageCache
}

func (d *diContainer) UserRepo(ctx context.Context) *postgresrepo.UserRepository {
	if d.userRepo == nil {
		d.userRepo = postgresrepo.NewUserRepository(d.DB(ctx))
	}

	return d.userRepo
}

func (d *diContainer) ParkingRepo(ctx context.Context) *postgresrepo.ParkingRepository {
	if d.parkingRepo == nil {
		d.parkingRepo = postgresrepo.NewParkingRepository(d.DB(ctx))
	}

	return d.parkingRepo
}

func (d *diContainer) ParkingPhotoRepo(ctx context.Context) *postgresrepo.ParkingPhotoRepo {
	if d.parkingPhotoRepo == nil {
		d.parkingPhotoRepo = postgresrepo.NewParkingPhotoRepository(d.DB(ctx))
	}

	return d.parkingPhotoRepo
}

func (d *diContainer) ConversationRepo(ctx context.Context) *postgresrepo.ConversationRepository {
	if d.conversationRepo == nil {
		d.conversationRepo = postgresrepo.NewConversationRepository(d.DB(ctx))
	}

	return d.conversationRepo
}

func (d *diContainer) MessageRepo(ctx context.Context) *postgresrepo.MessageRepository {
	if d.messageRepo == nil {
		d.messageRepo = postgresrepo.NewMessageRepository(d.DB(ctx))
	}

	return d.messageRepo
}

func (d *diContainer) PushTokenRepo(ctx context.Context) *postgresrepo.PushTokenRepository {
	if d.pushTokenRepo == nil {
		d.pushTokenRepo = postgresrepo.NewPushTokenRepository(d.DB(ctx))
	}

	return d.pushTokenRepo
}

func (d *diContainer) ReviewRepo(ctx context.Context) *postgresrepo.ReviewRepository {
	if d.reviewRepo == nil {
		d.reviewRepo = postgresrepo.NewReviewRepository(d.DB(ctx))
	}

	return d.reviewRepo
}

func (d *diContainer) BookingRepo(ctx context.Context) *postgresrepo.BookingRepository {
	if d.bookingRepo == nil {
		d.bookingRepo = postgresrepo.NewBookingRepository(d.DB(ctx))
	}

	return d.bookingRepo
}

func (d *diContainer) PaymentRepo(ctx context.Context) *postgresrepo.PaymentRepository {
	if d.paymentRepo == nil {
		d.paymentRepo = postgresrepo.NewPaymentRepository(d.DB(ctx))
	}

	return d.paymentRepo
}

func (d *diContainer) OAuthRepo(ctx context.Context) *postgresrepo.OAuthProviderRepository {
	if d.oauthRepo == nil {
		d.oauthRepo = postgresrepo.NewOAuthProviderRepository(d.DB(ctx))
	}

	return d.oauthRepo
}

func (d *diContainer) SessionRepo(ctx context.Context) *postgresrepo.RefreshTokenRepository {
	if d.sessionRepo == nil {
		d.sessionRepo = postgresrepo.NewRefreshTokenRepository(d.DB(ctx))
	}

	return d.sessionRepo
}

func (d *diContainer) UserService(ctx context.Context) *application.UserService {
	if d.userService == nil {
		d.userService = application.NewUserService(
			d.UserRepo(ctx),
			d.SessionRepo(ctx),
			d.OAuthRepo(ctx),
			d.UserCache(),
			d.ParkingCache(),
			d.BookingCache(),
			d.BookingService(ctx),
			d.S3(),
			d.cfg.SigningKey,
			d.cfg.AccessTokenDuration,
			d.cfg.RefreshTokenDuration,
		)
	}

	return d.userService
}

func (d *diContainer) ParkingService(ctx context.Context) *application.ParkingService {
	if d.parkingService == nil {
		d.parkingService = application.NewParkingService(
			d.ParkingRepo(ctx),
			d.ParkingCache(),
			d.BookingRepo(ctx),
			d.ParkingPhotoRepo(ctx),
		)
	}

	return d.parkingService
}

func (d *diContainer) ParkingPhotoService(ctx context.Context) *application.ParkingPhotoService {
	if d.parkingPhotoService == nil {
		d.parkingPhotoService = application.NewParkingPhotoService(
			d.ParkingPhotoRepo(ctx),
			d.ParkingPhotoCache(),
			d.S3(),
			d.ParkingRepo(ctx),
		)
	}

	return d.parkingPhotoService
}

func (d *diContainer) ReviewService(ctx context.Context) *application.ReviewService {
	if d.reviewService == nil {
		d.reviewService = application.NewReviewService(
			d.ReviewRepo(ctx),
			d.ReviewCache(),
			d.ParkingCache(),
			d.ParkingRepo(ctx),
		)
	}

	return d.reviewService
}

func (d *diContainer) BookingService(ctx context.Context) *application.BookingService {
	if d.bookingService == nil {
		d.bookingService = application.NewBookingService(
			d.BookingRepo(ctx),
			d.BookingCache(),
			d.ParkingCache(),
			d.ParkingRepo(ctx),
			d.UserRepo(ctx),
			d.PaymentService(ctx),
			d.Logger(),
		)
	}

	return d.bookingService
}

func (d *diContainer) PaymentService(ctx context.Context) *application.PaymentService {
	if d.paymentService == nil {
		d.paymentService = application.NewPaymentService(
			d.Stripe(),
			d.UserRepo(ctx),
			d.PaymentRepo(ctx),
			d.BookingRepo(ctx),
		)
	}

	return d.paymentService
}

func (d *diContainer) ConversationService(ctx context.Context) *application.ConversationService {
	if d.convService == nil {
		d.convService = application.NewConversationService(
			d.ConversationRepo(ctx),
			d.ConversationCache(),
			d.UserRepo(ctx),
		)
	}

	return d.convService
}

func (d *diContainer) MessageService(ctx context.Context) *application.MessageService {
	if d.messageService == nil {
		d.messageService = application.NewMessageService(
			d.MessageRepo(ctx),
			d.MessageCache(),
			d.ConversationService(ctx),
			d.NotificationService(ctx),
		)
	}

	return d.messageService
}

func (d *diContainer) ExpoPushClient() *expo.Client {
	if d.expoPushClient == nil {
		d.expoPushClient = expo.NewClient(&d.cfg.Notifications, d.Logger())
	}

	return d.expoPushClient
}

func (d *diContainer) NotificationService(ctx context.Context) *application.NotificationService {
	if d.notificationService == nil {
		d.notificationService = application.NewNotificationService(
			d.PushTokenRepo(ctx),
			d.ExpoPushClient(),
			d.Logger(),
		)
	}

	return d.notificationService
}

func (d *diContainer) BookingReminderJob(ctx context.Context) *application.BookingReminderJob {
	if d.bookingReminderJob == nil {
		d.bookingReminderJob = application.NewBookingReminderJob(
			d.BookingRepo(ctx),
			d.BookingCache(),
			d.NotificationService(ctx),
			d.cfg.BookingReminder.NotificationTTL,
			d.cfg.BookingReminder.CheckInterval,
			d.Logger(),
		)
	}
	return d.bookingReminderJob
}

// RefundJob builds the job that retries refunds; app.go runs it.
func (d *diContainer) RefundJob(ctx context.Context) *application.RefundJob {
	return application.NewRefundJob(d.BookingRepo(ctx), d.PaymentService(ctx), refundCheckInterval, d.Logger())
}

func (d *diContainer) UserHandler(ctx context.Context) *handler.UserHandler {
	if d.userHandler == nil {
		d.userHandler = handler.NewUserHandler(
			d.UserService(ctx),
			d.Logger(),
		)

		// Registration of admin user on startup
		if err := registerAdmin(d.UserService(ctx), d.UserRepo(ctx), d.cfg, d.l); err != nil {
			d.l.Fatal("failed to register admin user", zap.Error(err))
		}
	}

	return d.userHandler
}

func (d *diContainer) ParkingHandler(ctx context.Context) *handler.ParkingHandler {
	if d.parkingHandler == nil {
		d.parkingHandler = handler.NewParkingHandler(
			d.ParkingService(ctx),
			d.Logger(),
		)
	}

	return d.parkingHandler
}

func (d *diContainer) BookingHandler(ctx context.Context) *handler.BookingHandler {
	if d.bookingHandler == nil {
		d.bookingHandler = handler.NewBookingHandler(
			d.BookingService(ctx),
			d.Logger(),
		)
	}

	return d.bookingHandler
}

func (d *diContainer) PaymentHandler(ctx context.Context) *handler.PaymentHandler {
	if d.paymentHandler == nil {
		d.paymentHandler = handler.NewPaymentHandler(
			d.PaymentService(ctx),
			d.Logger(),
		)
	}

	return d.paymentHandler
}

func (d *diContainer) ReviewHandler(ctx context.Context) *handler.ReviewHandler {
	if d.reviewHandler == nil {
		d.reviewHandler = handler.NewReviewHandler(
			d.ReviewService(ctx),
			d.Logger(),
		)
	}

	return d.reviewHandler
}

func (d *diContainer) ParkingPhotoHandler(ctx context.Context) *handler.ParkingPhotoHandler {
	if d.parkingPhotoHandler == nil {
		d.parkingPhotoHandler = handler.NewParkingPhotoHandler(
			d.ParkingPhotoService(ctx),
			d.Logger(),
		)
	}

	return d.parkingPhotoHandler
}

func (d *diContainer) OAuthHandler(ctx context.Context) *handler.OAuthHandler {
	if d.oauthHandler == nil && d.cfg.GoogleOAuth.ClientID != "" {
		d.oauthHandler = handler.NewOAuthHandler(
			d.UserService(ctx),
			d.Logger(),
			&d.cfg.GoogleOAuth,
		)
	}

	return d.oauthHandler
}

func (d *diContainer) ChatHandler(ctx context.Context) *handler.ChatHandler {
	if d.chatHandler == nil {
		d.chatHandler = handler.NewChatHandler(
			d.ConversationService(ctx),
			d.MessageService(ctx),
			d.ChatWSServer(),
			d.Logger(),
		)
	}

	return d.chatHandler
}

func (d *diContainer) NotificationHandler(ctx context.Context) *handler.NotificationHandler {
	if d.notificationHandler == nil {
		d.notificationHandler = handler.NewNotificationHandler(
			d.NotificationService(ctx),
			d.Logger(),
		)
	}

	return d.notificationHandler
}

func (d *diContainer) ChatWSServer() *chatws.Server {
	if d.chatWSServer == nil {
		d.chatWSServer = chatws.NewServer(
			d.l,
			[]byte(d.cfg.SigningKey),
			d.MessageService(context.Background()),
			d.ConversationService(context.Background()),
		)

		d.Closer().Add(closer.NewCloseFn("Chat Web Socket server", func(ctx context.Context) error {
			d.chatWSServer.Stop()
			return nil
		}))
	}

	return d.chatWSServer
}

func (d *diContainer) CallsWSServer(ctx context.Context) *callsws.Server {
	if d.callsWSServer == nil {
		d.callsWSServer = callsws.NewServer(
			d.l,
			[]byte(d.cfg.SigningKey),
			d.ConversationService(ctx),
			d.UserService(ctx),
			nil,
			callsws.TURNConfig{
				Credential: d.cfg.TURN.Credential,
				Enabled:    d.cfg.TURN.Enabled,
				URL:        d.cfg.TURN.URL,
				Username:   d.cfg.TURN.Username,
			},
		)

		d.Closer().Add(closer.NewCloseFn("Calls Web Socket server", func(ctx context.Context) error {
			d.callsWSServer.Stop()
			return nil
		}))
	}

	return d.callsWSServer
}

func (d *diContainer) HealthHandler(_ context.Context) *handler.HealthHandler {
	healthHandler, err := handler.NewHealthHandler(d.l, d.cfg, d.S3(), d.Stripe())
	if err != nil {
		d.l.Error("failed to initialize health handler", zap.Error(err))
		os.Exit(1)
	}
	return healthHandler
}

func (d *diContainer) HTTPServer(ctx context.Context) *http_server.Server {
	if d.httpServer == nil {
		router := http_server.NewRouter(
			d.UserHandler(ctx),
			d.OAuthHandler(ctx),
			d.ParkingHandler(ctx),
			d.ParkingPhotoHandler(ctx),
			d.ReviewHandler(ctx),
			d.BookingHandler(ctx),
			d.ChatHandler(ctx),
			d.ChatWSServer(),
			d.CallsWSServer(ctx),
			d.PaymentHandler(ctx),
			d.NotificationHandler(ctx),
			d.HealthHandler(ctx),
			d.Validator(),
			[]byte(d.cfg.SigningKey),
			d.cfg.Swagger.Enabled,
			swaggerdocs.SwaggerInfo.ReadDoc,
			d.l,
			d.cfg.HTTP.CORS,
		)
		d.httpServer = http_server.NewServer(&d.cfg.HTTP, router, d.l)

		d.Closer().Add(closer.NewCloseFn("HTTP Server", func(ctx context.Context) error {
			return d.httpServer.Shutdown(ctx)
		}))
	}

	return d.httpServer
}
