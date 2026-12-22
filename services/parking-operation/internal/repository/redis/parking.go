package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	cache "github.com/estmaxime/parkly/services/shared/cache/redis"

	"github.com/estmaxime/parkly/services/parking-operation/internal/service"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
)

const parkingKeyPrefix = "parking:"

var _ service.ParkingCache = (*ParkingRepository)(nil)

// ParkingRepository caches single listings, entry codes included: the service
// decides who sees them.
type ParkingRepository struct {
	rds *cache.Client
	ttl time.Duration
}

// NewParkingRepository returns a ParkingRepository on rds.
func NewParkingRepository(rds *cache.Client) *ParkingRepository {
	return &ParkingRepository{rds: rds, ttl: parkingTTL}
}

// SetParking caches a listing.
func (r *ParkingRepository) SetParking(ctx context.Context, parking *dto.Parking) error {
	if err := r.rds.SetJSON(ctx, parkingKeyPrefix+parking.Parking.ID.String(), parking, r.ttl); err != nil {
		return fmt.Errorf("cache parking: %w", err)
	}

	return nil
}

// GetParkingByID returns a cached listing.
func (r *ParkingRepository) GetParkingByID(ctx context.Context, id uuid.UUID) (*dto.Parking, error) {
	var p dto.Parking
	if err := r.rds.GetJSON(ctx, parkingKeyPrefix+id.String(), &p); err != nil {
		return nil, fmt.Errorf("get cached parking: %w", err)
	}

	return &p, nil
}

// InvalidateParking evicts a cached listing.
func (r *ParkingRepository) InvalidateParking(ctx context.Context, id uuid.UUID) error {
	if err := r.rds.Delete(ctx, parkingKeyPrefix+id.String()); err != nil {
		return fmt.Errorf("evict cached parking: %w", err)
	}

	return nil
}
