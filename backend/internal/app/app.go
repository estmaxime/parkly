package app

import (
	"context"
	"errors"
	"fmt"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler"
	"os"
	"os/signal"
	"syscall"
	"time"

	swaggerdocs "github.com/PureTeamLead/parkly/docs/swagger"
	"github.com/PureTeamLead/parkly/pkg/cache/redis"
	"github.com/PureTeamLead/parkly/pkg/logger"
	"github.com/PureTeamLead/parkly/pkg/storage/object/s3"

	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/config"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/postgres"
	redisrepo "github.com/PureTeamLead/parkly/internal/infrastructure/repository/redis"
	httpserver "github.com/PureTeamLead/parkly/internal/transport/http-server"
	stripeclient "github.com/PureTeamLead/parkly/pkg/payment/stripe"

	pgstore "github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/PureTeamLead/parkly/pkg/validation"
	"go.uber.org/zap"
)

const (
	shutdownTimeout           = 15 * time.Second
	httpServerShutdownTimeout = 10 * time.Second

	adminFirstName = "Parkly"
	adminLastName  = "Admin"
)

type App struct {
	cfg    *config.Config
	srv    *httpserver.Server
	logger *zap.Logger
	db     *pgstore.DB
	cache  *redis.RedisClient
	// payment service
}

// @title Parkly API
// @version 1.0
// @description Stable mobile-facing API routes for Parkly.
// @BasePath /api
//
// @tag.name Auth
// @tag.description Cookie-based authentication endpoints.
//
// @tag.name OAuth
// @tag.description Google OAuth login flow endpoints.
//
// @tag.name Users
// @tag.description User profile, avatar, and admin user-management endpoints.
//
// @tag.name Bookings
// @tag.description Booking creation, listing, lifecycle, and admin booking endpoints.
//
// @tag.name Reviews
// @tag.description Review creation, lookup, and deletion endpoints.
//
// @tag.name ParkingPhotos
// @tag.description Parking photo upload, management, ordering, and download endpoints.
//
// @tag.name Payments
// @tag.description Payment creation, lookup, and Stripe webhook endpoints.
//
// @tag.name Chat
// @tag.description Conversation, inbox, messaging, and websocket chat endpoints.
//
// @tag.name Parkings
// @tag.description Public parking explore and owner parking management endpoints.
//
// @securityDefinitions.apikey parkly_access
// @in cookie
// @name parkly_access
func InitApp(configPath string) (*App, error) {
	const op = "app.InitApp"
	ctx := context.Background()

	v, err := validation.NewValidator()
	if err != nil {
		return nil, fmt.Errorf("%s: create validator: %w", op, err)
	}

	l := logger.InitLogger()

	cfg, err := config.Load(configPath, v)
	if err != nil {
		return nil, fmt.Errorf("%s: load config: %w", op, err)
	}

	store, err := pgstore.New(ctx, cfg.DB)
	if err != nil {
		return nil, fmt.Errorf("%s: init postgres storage: %w", op, err)
	}

	rds, err := redis.NewClient(ctx, &cfg.RedisConfig)
	if err != nil {
		return nil, fmt.Errorf("%s: init redis client: %w", op, err)
	}

	s3Client, err := s3.NewClient(ctx, &cfg.S3)
	if err != nil {
		return nil, fmt.Errorf("%s: init s3 client: %w", op, err)
	}

	// Postgres Repositories
	userRepo := postgres.NewUserRepository(store)
	refreshTokenRepo := postgres.NewRefreshTokenRepository(store)
	oauthProviderRepo := postgres.NewOAuthProviderRepository(store)
	parkingRepo := postgres.NewParkingRepository(store)
	parkingPhotoRepo := postgres.NewParkingPhotoRepository(store)
	reviewRepo := postgres.NewReviewRepository(store)
	bookingRepo := postgres.NewBookingRepository(store)
	paymentRepo := postgres.NewPaymentRepository(store)
	conversationRepo := postgres.NewConversationRepository(store)
	messageRepo := postgres.NewMessageRepository(store)

	// Cache repositories
	userCacheRepo := redisrepo.NewUserRepository(rds, cfg.CacheTTL.User)
	parkingCacheRepo := redisrepo.NewParkingRepository(rds, cfg.CacheTTL.Parking)
	photoCacheRepo := redisrepo.NewParkingPhotoRepository(rds, cfg.CacheTTL.ParkingPhoto)
	reviewCacheRepo := redisrepo.NewReviewRepository(rds, cfg.CacheTTL.Review)
	bookingCacheRepo := redisrepo.NewBookingRepository(rds, cfg.CacheTTL.Booking)
	conversationCacheRepo := redisrepo.NewConversationRepository(rds, cfg.CacheTTL.Conversation)
	messageCacheRepo := redisrepo.NewMessageRepository(rds, cfg.CacheTTL.Message)

	// Services
	userService := application.NewUserService(
		userRepo,
		refreshTokenRepo,
		oauthProviderRepo,
		userCacheRepo,
		s3Client,
		cfg.SigningKey,
		cfg.AccessTokenDuration,
		cfg.RefreshTokenDuration,
	)
	parkingService := application.NewParkingService(parkingRepo, parkingCacheRepo)
	parkingPhotoService := application.NewParkingPhotoService(parkingPhotoRepo, photoCacheRepo, s3Client)
	reviewService := application.NewReviewService(reviewRepo, reviewCacheRepo, parkingCacheRepo)
	bookingService := application.NewBookingService(bookingRepo, bookingCacheRepo, parkingCacheRepo)
	conversationService := application.NewConversationService(conversationRepo, conversationCacheRepo)
	messageService := application.NewMessageService(messageRepo, messageCacheRepo, conversationService)

	var paymentHandler *handler.PaymentHandler
	if cfg.Stripe.SecretKey != "" {
		stripeClient := stripeclient.NewClient(ctx, &cfg.Stripe)
		paymentService := application.NewPaymentService(stripeClient, userRepo, paymentRepo)
		paymentHandler = handler.NewPaymentHandler(paymentService, l)
	}

	// Registration of admin user on startup
	if err = registerAdmin(userService, userRepo, cfg, l); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	// Handlers
	userHandler := handler.NewUserHandler(
		userService,
		l,
	)
	parkingHandler := handler.NewParkingHandler(parkingService, l)
	parkingPhotoHandler := handler.NewParkingPhotoHandler(parkingPhotoService, l)
	reviewHandler := handler.NewReviewHandler(reviewService, l)
	bookingHandler := handler.NewBookingHandler(bookingService, l)
	chatHandler := handler.NewChatHandler(conversationService, messageService, l)

	var oauthHandler *handler.OAuthHandler
	if cfg.GoogleOAuth.ClientID != "" {
		oauthHandler = handler.NewOAuthHandler(
			userService,
			l,
			&cfg.GoogleOAuth,
		)
	}

	signingKey := []byte(cfg.SigningKey)
	router := httpserver.NewRouter(
		userHandler,
		oauthHandler,
		parkingHandler,
		parkingPhotoHandler,
		reviewHandler,
		bookingHandler,
		chatHandler,
		paymentHandler,
		v,
		signingKey,
		cfg.Swagger.Enabled,
		swaggerdocs.SwaggerInfo.ReadDoc,
		l,
		cfg.HTTP.CORS,
	)
	server := httpserver.NewServer(cfg.HTTP, router, l)

	return &App{
		cfg:    cfg,
		srv:    server,
		logger: l,
		db:     store,
		cache:  rds,
	}, nil
}

func (a *App) Run() {
	a.logger.Info("storage ready")

	serverDone := make(chan struct{})
	go func() {
		defer close(serverDone)
		a.logger.Info(
			"starting http server",
			zap.String("host", a.cfg.HTTP.Host),
			zap.String("port", a.cfg.HTTP.Port),
		)
		a.srv.Run()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	select {
	case sig := <-sigCh:
		a.logger.Info("shutdown signal received", zap.String("signal", sig.String()))
		a.srv.Shutdown()
		select {
		case <-serverDone:
		case <-time.After(httpServerShutdownTimeout):
			a.logger.Warn("server did not stop within timeout")
		}
	case <-serverDone:
		a.logger.Warn("http server stopped unexpectedly")
	}

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	a.shutdown(ctx)
}

func (a *App) shutdown(ctx context.Context) {
	if a.srv != nil {
		a.srv.Shutdown()
	}

	if a.db != nil {
		a.db.Close()
		a.logger.Info("database connection closed")
	}

	if a.cache != nil {
		if err := a.cache.Close(ctx); err != nil {
			a.logger.Error("failed to close redis client", zap.Error(err))
		} else {
			a.logger.Info("redis client closed")
		}
	}
	_ = a.logger.Sync()
	a.logger.Info("app shutdown complete")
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
