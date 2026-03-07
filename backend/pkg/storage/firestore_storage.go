package storage

import (
	"context"

	repositories "parkly-backend/internal/repositories"
	"parkly-backend/internal/services"
	clients "parkly-backend/pkg/storage/clients"
)

type FirestoreStorage struct {
	parkingRepo      *repositories.ParkingRepo
	parkingPhotoRepo *repositories.ParkingPhotoRepo
	close            func() error
}

func newFirestoreStorage(ctx context.Context, projectID string) (*FirestoreStorage, error) {
	client, err := clients.NewFirestoreClient(ctx, projectID)
	if err != nil {
		return nil, err
	}

	return &FirestoreStorage{
		parkingRepo:      repositories.NewParkingRepo(client),
		parkingPhotoRepo: repositories.NewParkingPhotoRepo(client),
		close:            client.Close,
	}, nil
}

func (*FirestoreStorage) Driver() string { return "firestore" }

func (s *FirestoreStorage) ParkingRepository() services.ParkingRepository { return s.parkingRepo }
func (s *FirestoreStorage) PhotoReadRepository() services.PhotoReadRepository {
	return s.parkingPhotoRepo
}
func (s *FirestoreStorage) ParkingPhotoRepository() services.ParkingPhotoRepository {
	return s.parkingPhotoRepo
}
func (s *FirestoreStorage) ParkingOwnerChecker() services.ParkingOwnerChecker { return s.parkingRepo }

func (s *FirestoreStorage) Close() error { return s.close() }
