package storage

import (
	"context"
	"fmt"
	"strings"

	"parkly-backend/internal/services"
	clients "parkly-backend/pkg/storage/clients"
)

type DBConfig = clients.DBConfig

type Storage interface {
	Driver() string
	ParkingRepository() services.ParkingRepository
	PhotoReadRepository() services.PhotoReadRepository
	ParkingPhotoRepository() services.ParkingPhotoRepository
	ParkingOwnerChecker() services.ParkingOwnerChecker
	Close() error
}

type Config struct {
	Driver             string
	FirestoreProjectID string
	DB                 clients.DBConfig
}

func New(ctx context.Context, cfg Config) (Storage, error) {
	driver := strings.ToLower(strings.TrimSpace(cfg.Driver))

	switch driver {
	case "firestore":
		return newFirestoreStorage(ctx, cfg.FirestoreProjectID)
	case "postgres":
		return newPostgresStorage(ctx, cfg.DB)
	default:
		return nil, fmt.Errorf("unsupported storage driver %q", driver)
	}
}
