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

const parkingsCollection = "parkings"

type ParkingRepo struct {
	client *firestore.Client
}

func NewParkingRepo(client *firestore.Client) *ParkingRepo {
	return &ParkingRepo{client: client}
}

func (r *ParkingRepo) Create(ctx context.Context, parking *entities.Parking) error {
	dto := dtos.ParkingDTOFromEntity(parking)
	_, err := r.client.Collection(parkingsCollection).Doc(dto.ID).Set(ctx, dto)
	return err
}

func (r *ParkingRepo) GetByID(ctx context.Context, id uuid.UUID) (*entities.Parking, error) {
	doc, err := r.client.Collection(parkingsCollection).Doc(id.String()).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, repoerrors.NewParkingNotFoundError(id)
		}
		return nil, fmt.Errorf("get parking %s: %w", id, err)
	}

	var dto dtos.ParkingDTO
	if err := doc.DataTo(&dto); err != nil {
		return nil, fmt.Errorf("decode parking %s: %w", id, err)
	}

	return dto.ToEntity()
}

func (r *ParkingRepo) List(ctx context.Context) ([]*entities.Parking, error) {
	iter := r.client.Collection(parkingsCollection).Documents(ctx)
	defer iter.Stop()

	var result []*entities.Parking
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("list parkings: %w", err)
		}

		var dto dtos.ParkingDTO
		if err := doc.DataTo(&dto); err != nil {
			return nil, fmt.Errorf("decode parking: %w", err)
		}

		entity, err := dto.ToEntity()
		if err != nil {
			return nil, err
		}
		result = append(result, entity)
	}

	return result, nil
}

func (r *ParkingRepo) ListByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]*entities.Parking, error) {
	iter := r.client.Collection(parkingsCollection).Where("owner_id", "==", ownerID.String()).Documents(ctx)
	defer iter.Stop()

	var result []*entities.Parking
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("list parkings by owner: %w", err)
		}

		var dto dtos.ParkingDTO
		if err := doc.DataTo(&dto); err != nil {
			return nil, fmt.Errorf("decode parking: %w", err)
		}

		entity, err := dto.ToEntity()
		if err != nil {
			return nil, err
		}
		result = append(result, entity)
	}

	return result, nil
}

func (r *ParkingRepo) Update(ctx context.Context, parking *entities.Parking) error {
	dto := dtos.ParkingDTOFromEntity(parking)
	_, err := r.client.Collection(parkingsCollection).Doc(dto.ID).Set(ctx, dto)
	return err
}

func (r *ParkingRepo) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.client.Collection(parkingsCollection).Doc(id.String()).Delete(ctx)
	return err
}
