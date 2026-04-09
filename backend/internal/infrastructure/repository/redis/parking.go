package redis

import (
	"context"
	"fmt"
	application "github.com/PureTeamLead/parkly/internal/application/dto"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	pkgredis "github.com/PureTeamLead/parkly/pkg/cache/redis"
	"github.com/google/uuid"
)

const (
	parkingKeyPrefix      = "parking:"
	parkingOwnerKeyPrefix = "parking:owner:"
	parkingExploreKey     = "parking:explore"
)

type ParkingRepository struct {
	rds *pkgredis.RedisClient
	ttl time.Duration
}

func NewParkingRepository(rds *pkgredis.RedisClient, ttl time.Duration) *ParkingRepository {
	return &ParkingRepository{rds: rds, ttl: ttl}
}

func (r *ParkingRepository) SetParking(ctx context.Context, parking *aggregate.Parking) error {
	const op = "redis.(ParkingRepository).SetParking"
	if err := r.rds.SetJSON(ctx, parkingKeyPrefix+parking.ID.String(), parking, r.ttl); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *ParkingRepository) GetParkingByID(ctx context.Context, id uuid.UUID) (*aggregate.Parking, error) {
	const op = "redis.(ParkingRepository).GetParkingByID"
	var p aggregate.Parking
	if err := r.rds.GetJSON(ctx, parkingKeyPrefix+id.String(), &p); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return &p, nil
}

func (r *ParkingRepository) DeleteParking(ctx context.Context, id uuid.UUID) error {
	const op = "redis.(ParkingRepository).DeleteParking"
	if err := r.rds.Delete(ctx, parkingKeyPrefix+id.String()); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *ParkingRepository) SetParkingList(ctx context.Context, ownerID uuid.UUID, parkings []*aggregate.Parking) error {
	const op = "redis.(ParkingRepository).SetParkingList"
	if err := r.rds.SetJSON(ctx, parkingOwnerKeyPrefix+ownerID.String(), parkings, r.ttl); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *ParkingRepository) GetParkingList(ctx context.Context, ownerID uuid.UUID) ([]*aggregate.Parking, error) {
	const op = "redis.(ParkingRepository).GetParkingList"
	var parkings []*aggregate.Parking
	if err := r.rds.GetJSON(ctx, parkingOwnerKeyPrefix+ownerID.String(), &parkings); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return parkings, nil
}

func (r *ParkingRepository) DeleteParkingList(ctx context.Context, ownerID uuid.UUID) error {
	const op = "redis.(ParkingRepository).DeleteParkingList"
	if err := r.rds.Delete(ctx, parkingOwnerKeyPrefix+ownerID.String()); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// SetExploreList caches the raw unfiltered parking list used by ExploreList.
// exploreTTL is kept short (caller decides, typically 5m) because this list changes on any publish/delete.
func (r *ParkingRepository) SetExploreList(ctx context.Context, parkings []*application.ExploreParking, exploreTTL time.Duration) error {
	const op = "redis.(ParkingRepository).SetExploreList"
	if err := r.rds.SetJSON(ctx, parkingExploreKey, parkings, exploreTTL); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *ParkingRepository) GetExploreList(ctx context.Context) ([]*application.ExploreParking, error) {
	const op = "redis.(ParkingRepository).GetExploreList"
	var parkings []*application.ExploreParking
	if err := r.rds.GetJSON(ctx, parkingExploreKey, &parkings); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return parkings, nil
}

func (r *ParkingRepository) DeleteExploreList(ctx context.Context) error {
	const op = "redis.(ParkingRepository).DeleteExploreList"
	if err := r.rds.Delete(ctx, parkingExploreKey); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// InvalidateParking atomically evicts by-ID, owner-list, and explore-list in one DEL call.
func (r *ParkingRepository) InvalidateParking(ctx context.Context, id uuid.UUID, ownerID uuid.UUID) error {
	const op = "redis.(ParkingRepository).InvalidateParking"
	keys := []string{
		parkingKeyPrefix + id.String(),
		parkingOwnerKeyPrefix + ownerID.String(),
		parkingExploreKey,
	}
	if err := r.rds.Delete(ctx, keys...); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}
