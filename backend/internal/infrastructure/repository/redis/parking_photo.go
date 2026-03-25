package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	pkgredis "github.com/PureTeamLead/parkly/pkg/cache/redis"
	"github.com/google/uuid"
)

const (
	parkingPhotoKeyPrefix        = "parking_photo:"
	parkingPhotosByParkingPrefix = "parking_photos:parking:"
)

type ParkingPhotoRepository struct {
	rds *pkgredis.RedisClient
	ttl time.Duration
}

func NewParkingPhotoRepository(rds *pkgredis.RedisClient, ttl time.Duration) *ParkingPhotoRepository {
	return &ParkingPhotoRepository{rds: rds, ttl: ttl}
}

func (r *ParkingPhotoRepository) SetPhoto(ctx context.Context, photo *aggregates.ParkingPhoto) error {
	const op = "redis.(ParkingPhotoRepository).SetPhoto"
	if err := r.rds.SetJSON(ctx, parkingPhotoKeyPrefix+photo.ID.String(), photo, r.ttl); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *ParkingPhotoRepository) GetPhotoByID(ctx context.Context, id uuid.UUID) (*aggregates.ParkingPhoto, error) {
	const op = "redis.(ParkingPhotoRepository).GetPhotoByID"
	var photo aggregates.ParkingPhoto
	if err := r.rds.GetJSON(ctx, parkingPhotoKeyPrefix+id.String(), &photo); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return &photo, nil
}

func (r *ParkingPhotoRepository) DeletePhoto(ctx context.Context, id uuid.UUID) error {
	const op = "redis.(ParkingPhotoRepository).DeletePhoto"
	if err := r.rds.Delete(ctx, parkingPhotoKeyPrefix+id.String()); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *ParkingPhotoRepository) SetPhotosByParkingID(ctx context.Context, parkingID uuid.UUID, photos []*aggregates.ParkingPhoto) error {
	const op = "redis.(ParkingPhotoRepository).SetPhotosByParkingID"
	if err := r.rds.SetJSON(ctx, parkingPhotosByParkingPrefix+parkingID.String(), photos, r.ttl); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *ParkingPhotoRepository) GetPhotosByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregates.ParkingPhoto, error) {
	const op = "redis.(ParkingPhotoRepository).GetPhotosByParkingID"
	var photos []*aggregates.ParkingPhoto
	if err := r.rds.GetJSON(ctx, parkingPhotosByParkingPrefix+parkingID.String(), &photos); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return photos, nil
}

func (r *ParkingPhotoRepository) DeletePhotosByParkingID(ctx context.Context, parkingID uuid.UUID) error {
	const op = "redis.(ParkingPhotoRepository).DeletePhotosByParkingID"
	if err := r.rds.Delete(ctx, parkingPhotosByParkingPrefix+parkingID.String()); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// InvalidatePhoto evicts both the single-photo entry and the parking's photo list in one DEL call.
func (r *ParkingPhotoRepository) InvalidatePhoto(ctx context.Context, photoID uuid.UUID, parkingID uuid.UUID) error {
	const op = "redis.(ParkingPhotoRepository).InvalidatePhoto"
	keys := []string{
		parkingPhotoKeyPrefix + photoID.String(),
		parkingPhotosByParkingPrefix + parkingID.String(),
	}
	if err := r.rds.Delete(ctx, keys...); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}
