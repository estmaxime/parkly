package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	cache "github.com/estmaxime/parkly/services/shared/cache/redis"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service"
)

const (
	parkingPhotoKeyPrefix        = "parking_photo:"
	parkingPhotosByParkingPrefix = "parking_photos:parking:"
)

var _ service.ParkingPhotoCache = (*ParkingPhotoRepository)(nil)

// ParkingPhotoRepository caches single photos and each listing's photo list.
type ParkingPhotoRepository struct {
	rds *cache.Client
	ttl time.Duration
}

// NewParkingPhotoRepository returns a ParkingPhotoRepository on rds.
func NewParkingPhotoRepository(rds *cache.Client) *ParkingPhotoRepository {
	return &ParkingPhotoRepository{rds: rds, ttl: parkingPhotoTTL}
}

// SetPhoto caches one photo.
func (r *ParkingPhotoRepository) SetPhoto(ctx context.Context, photo *aggregate.ParkingPhoto) error {
	if err := r.rds.SetJSON(ctx, parkingPhotoKeyPrefix+photo.ID.String(), photo, r.ttl); err != nil {
		return fmt.Errorf("cache parking photo: %w", err)
	}

	return nil
}

// GetPhotoByID returns one cached photo.
func (r *ParkingPhotoRepository) GetPhotoByID(ctx context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error) {
	var photo aggregate.ParkingPhoto
	if err := r.rds.GetJSON(ctx, parkingPhotoKeyPrefix+id.String(), &photo); err != nil {
		return nil, fmt.Errorf("get cached parking photo: %w", err)
	}

	return &photo, nil
}

// SetPhotosByParkingID caches a listing's photo list.
func (r *ParkingPhotoRepository) SetPhotosByParkingID(
	ctx context.Context, parkingID uuid.UUID, photos []*aggregate.ParkingPhoto,
) error {
	if err := r.rds.SetJSON(ctx, parkingPhotosByParkingPrefix+parkingID.String(), photos, r.ttl); err != nil {
		return fmt.Errorf("cache parking photo list: %w", err)
	}

	return nil
}

// GetPhotosByParkingID returns a listing's cached photo list.
func (r *ParkingPhotoRepository) GetPhotosByParkingID(
	ctx context.Context, parkingID uuid.UUID,
) ([]*aggregate.ParkingPhoto, error) {
	var photos []*aggregate.ParkingPhoto
	if err := r.rds.GetJSON(ctx, parkingPhotosByParkingPrefix+parkingID.String(), &photos); err != nil {
		return nil, fmt.Errorf("get cached parking photo list: %w", err)
	}

	return photos, nil
}

// DeletePhotosByParkingID evicts a listing's cached photo list.
func (r *ParkingPhotoRepository) DeletePhotosByParkingID(ctx context.Context, parkingID uuid.UUID) error {
	if err := r.rds.Delete(ctx, parkingPhotosByParkingPrefix+parkingID.String()); err != nil {
		return fmt.Errorf("evict cached parking photo list: %w", err)
	}

	return nil
}

// InvalidatePhoto evicts the single-photo entry and the listing's photo list in one DEL.
func (r *ParkingPhotoRepository) InvalidatePhoto(ctx context.Context, photoID, parkingID uuid.UUID) error {
	keys := []string{parkingPhotoKeyPrefix + photoID.String(), parkingPhotosByParkingPrefix + parkingID.String()}
	if err := r.rds.Delete(ctx, keys...); err != nil {
		return fmt.Errorf("evict cached parking photo: %w", err)
	}

	return nil
}
