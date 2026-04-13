package app

import (
	"context"
	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/config"
	postgresrepo "github.com/PureTeamLead/parkly/internal/infrastructure/repository/postgres"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler"
	"github.com/PureTeamLead/parkly/pkg/cache/redis"
	"github.com/PureTeamLead/parkly/pkg/closer"
	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"go.uber.org/zap"
	"os"
)

// TODO: complete and inject into app.go

type diContainer struct {
	// config
	cfg *config.Config

	// log
	l *zap.Logger

	db    *postgres.DB
	cache *redis.RedisClient
	//eventBus events.EventBus

	// Repositories
	oauthRepo        *postgresrepo.OAuthProviderRepository
	sessionRepo      *postgresrepo.RefreshTokenRepository
	userRepo         *postgresrepo.UserRepository
	parkingRepo      *postgresrepo.ParkingRepository
	parkingPhotoRepo *postgresrepo.ParkingPhotoRepo
	reviewRepo       *postgresrepo.ReviewRepository
	bookingRepo      *postgresrepo.BookingRepository
	paymentRepo      *postgresrepo.PaymentRepository

	// Services
	userService         *application.UserService
	parkingService      *application.ParkingService
	parkingPhotoService *application.ParkingPhotoService
	bookingService      *application.BookingService
	paymentService      *application.PaymentService
	reviewService       *application.ReviewService

	// API
	userHandler    *handler.UserHandler
	parkingHandler *handler.ParkingHandler
	bookingHandler *handler.BookingHandler
	//paymentHandler handler.PaymentHandler
	reviewHandler       *handler.ReviewHandler
	parkingPhotoHandler *handler.ParkingPhotoHandler
	oauthHandler        *handler.OAuthHandler
}

func newDIContainer(cfg *config.Config, l *zap.Logger) *diContainer {
	return &diContainer{cfg: cfg, l: l}
}

func (d *diContainer) DB(ctx context.Context) *postgres.DB {
	if d.db == nil {
		store, err := postgres.New(ctx, d.cfg.DB)
		if err != nil {
			d.l.Error("failed to initialize postgres storage", zap.Error(err))
			os.Exit(1)
		}

		closer.Add("Postgres DB", func(_ context.Context) error {
			store.Close()
			return nil
		})

		d.db = store
	}

	return d.db
}

func (d *diContainer) Cache() *redis.RedisClient {
	if d.cache == nil {
		c, err := redis.NewClient(context.Background(), &d.cfg.RedisConfig)
		if err != nil {
			d.l.Error("failed to initialize redis client", zap.Error(err))
			os.Exit(1)
		}

		closer.Add("Redis", func(ctx context.Context) error {
			return c.Close(ctx)
		})

		d.cache = c
	}

	return d.cache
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

//func (d *diContainer) SessionRepo() repository.SessionRepo {
//	if d.sessionRepo == nil {
//		d.sessionRepo = repository.NewSessionRepo(d.DB(), d.Cache())
//	}
//
//	return d.sessionRepo
//}
//
//func (d *diContainer) NotificationRepo() repository.NotificationRepo {
//	if d.notificationRepo == nil {
//		d.notificationRepo = repository.NewNotificationRepo(d.DB())
//	}
//
//	return d.notificationRepo
//}
//
//func (d *diContainer) AuthService() service.AuthService {
//	if d.authService == nil {
//		d.authService = service.NewAuthService(d.UserRepo(), d.SessionRepo(), d.Cache(), d.EventBus())
//	}
//
//	return d.authService
//}
//
//func (d *diContainer) UserService() service.UserService {
//	if d.userService == nil {
//		d.userService = service.NewUserService(d.UserRepo(), d.AuthService(), d.EventBus())
//	}
//
//	return d.userService
//}
//
//func (d *diContainer) NotificationService() service.NotificationService {
//	if d.notificationService == nil {
//		d.notificationService = service.NewNotificationService(d.NotificationRepo(), d.UserService(), d.EventBus())
//	}
//
//	return d.notificationService
//}
//
//func (d *diContainer) Handler() api.Handler {
//	if d.handler == nil {
//		d.handler = api.NewHandler(
//			d.UserService(),
//			d.AuthService(),
//			d.NotificationService(),
//		)
//	}
//
//	return d.handler
//}
