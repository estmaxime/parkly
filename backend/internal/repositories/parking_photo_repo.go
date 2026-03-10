package repositories

import (
	"context"
	"fmt"

	"parkly-backend/internal/domain/entities"
	dtos "parkly-backend/internal/infrastructure/storage/firestore/dto"
	repoerrors "parkly-backend/internal/repositories/errors"

	"cloud.google.com/go/firestore"
	"github.com/google/uuid"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const parkingPhotosCollection = "parking_photos"

type ParkingPhotoRepo struct {
	client *firestore.Client
}

func NewParkingPhotoRepo(client *firestore.Client) *ParkingPhotoRepo {
	return &ParkingPhotoRepo{client: client}
}

func (r *ParkingPhotoRepo) Create(ctx context.Context, photo *entities.ParkingPhoto) error {
	dto := dtos.ParkingPhotoDTOFromEntity(photo)
	_, err := r.client.Collection(parkingPhotosCollection).Doc(dto.ID).Set(ctx, dto)
	return err
}

func (r *ParkingPhotoRepo) GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*entities.ParkingPhoto, error) {
	iter := r.client.Collection(parkingPhotosCollection).Where("parking_id", "==", parkingID.String()).Documents(ctx)
	defer iter.Stop()

	var result []*entities.ParkingPhoto
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("query photos by parking: %w", err)
		}

		var dto dtos.ParkingPhotoDTO
		if err := doc.DataTo(&dto); err != nil {
			return nil, fmt.Errorf("decode photo: %w", err)
		}

		entity, err := dto.ToEntity()
		if err != nil {
			return nil, err
		}
		result = append(result, entity)
	}

	return result, nil
}

func (r *ParkingPhotoRepo) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.client.Collection(parkingPhotosCollection).Doc(id.String()).Delete(ctx)
	return err
}

func (r *ParkingPhotoRepo) GetByID(ctx context.Context, id uuid.UUID) (*entities.ParkingPhoto, error) {
	doc, err := r.client.Collection(parkingPhotosCollection).Doc(id.String()).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, repoerrors.NewParkingPhotoNotFoundError(id)
		}
		return nil, fmt.Errorf("get parking photo %s: %w", id, err)
	}

	var dto dtos.ParkingPhotoDTO
	if err := doc.DataTo(&dto); err != nil {
		return nil, fmt.Errorf("decode parking photo %s: %w", id, err)
	}

	return dto.ToEntity()
}

func (r *ParkingPhotoRepo) Update(ctx context.Context, photo *entities.ParkingPhoto) error {
	dto := dtos.ParkingPhotoDTOFromEntity(photo)
	_, err := r.client.Collection(parkingPhotosCollection).Doc(dto.ID).Set(ctx, dto)
	return err
}

func (r *ParkingPhotoRepo) CountByParkingID(ctx context.Context, parkingID uuid.UUID) (int, error) {
	photos, err := r.GetByParkingID(ctx, parkingID)
	if err != nil {
		return 0, err
	}
	return len(photos), nil
}
