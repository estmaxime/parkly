package storage

import (
	"context"
	"database/sql"

	repositories "parkly-backend/internal/repositories"
	"parkly-backend/internal/services"
	clients "parkly-backend/pkg/storage/clients"
)

type PostgresStorage struct {
	db               *sql.DB
	parkingRepo      *repositories.ParkingPostgresRepo
	parkingPhotoRepo *repositories.ParkingPhotoPostgresRepo
}

func newPostgresStorage(ctx context.Context, cfg clients.DBConfig) (*PostgresStorage, error) {
	db, err := clients.NewPostgres(ctx, cfg)
	if err != nil {
		return nil, err
	}

	return &PostgresStorage{
		db:               db,
		parkingRepo:      repositories.NewParkingPostgresRepo(db),
		parkingPhotoRepo: repositories.NewParkingPhotoPostgresRepo(db),
	}, nil
}

func (*PostgresStorage) Driver() string { return "postgres" }

func (s *PostgresStorage) ParkingRepository() services.ParkingRepository { return s.parkingRepo }
func (s *PostgresStorage) PhotoReadRepository() services.PhotoReadRepository {
	return s.parkingPhotoRepo
}
func (s *PostgresStorage) ParkingPhotoRepository() services.ParkingPhotoRepository {
	return s.parkingPhotoRepo
}
func (s *PostgresStorage) ParkingOwnerChecker() services.ParkingOwnerChecker { return s.parkingRepo }

func (s *PostgresStorage) Close() error { return s.db.Close() }
