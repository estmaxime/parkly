package redis_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	cache "github.com/estmaxime/parkly/services/shared/cache/redis"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/repository/redis"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
)

func newTestParkingDTO() *dto.Parking {
	now := time.Now().UTC()
	avg, code := 4.2, "4321"

	return &dto.Parking{
		Parking: &aggregate.Parking{
			ID:             entity.ParkingID(uuid.New()),
			OwnerID:        entity.UserID(uuid.New()),
			Title:          "Test Parking",
			SpotType:       entity.SpotTypeDriveway,
			MaxVehicleSize: entity.VehicleSizeCompact,
			Rate:           entity.ParkingRate{MinimumBookingDurationHours: 1},
			Rules:          &entity.AccessRules{RequiresEntryCode: true, EntryCode: &code},
			CreatedAt:      now,
			UpdatedAt:      now,
		},
		Stats:    &dto.ParkingStats{TotalBookings: 5, RatingAvg: &avg, RatingCount: 3},
		PhotoIDs: []uuid.UUID{uuid.New()},
	}
}

func TestParkingRepository_SetAndGetParking(t *testing.T) {
	t.Parallel()

	repo := redis.NewParkingRepository(newTestRedisClient(t))
	ctx := context.Background()
	parking := newTestParkingDTO()

	if err := repo.SetParking(ctx, parking); err != nil {
		t.Fatalf("SetParking: %v", err)
	}

	got, err := repo.GetParkingByID(ctx, parking.Parking.ID.UUID())
	if err != nil {
		t.Fatalf("GetParkingByID: %v", err)
	}

	if got.Parking.Title != parking.Parking.Title {
		t.Errorf("Title: want %v, got %v", parking.Parking.Title, got.Parking.Title)
	}

	if got.Stats.RatingAvg == nil || *got.Stats.RatingAvg != *parking.Stats.RatingAvg {
		t.Errorf("RatingAvg: want %v, got %v", *parking.Stats.RatingAvg, got.Stats.RatingAvg)
	}

	if got.Parking.Rules.EntryCode == nil || *got.Parking.Rules.EntryCode != "4321" {
		t.Errorf("entry code lost: %+v", got.Parking.Rules)
	}
}

func TestParkingRepository_InvalidateParking(t *testing.T) {
	t.Parallel()

	repo := redis.NewParkingRepository(newTestRedisClient(t))
	ctx := context.Background()
	parking := newTestParkingDTO()

	if err := repo.SetParking(ctx, parking); err != nil {
		t.Fatalf("SetParking: %v", err)
	}

	if err := repo.InvalidateParking(ctx, parking.Parking.ID.UUID()); err != nil {
		t.Fatalf("InvalidateParking: %v", err)
	}

	if _, err := repo.GetParkingByID(ctx, parking.Parking.ID.UUID()); !errors.Is(err, cache.ErrNotFound) {
		t.Errorf("expected ErrNotFound after invalidation, got: %v", err)
	}
}

func TestParkingRepository_GetParkingByID_NotFound(t *testing.T) {
	t.Parallel()

	repo := redis.NewParkingRepository(newTestRedisClient(t))

	if _, err := repo.GetParkingByID(context.Background(), uuid.New()); !errors.Is(err, cache.ErrNotFound) {
		t.Errorf("expected ErrNotFound for missing key, got: %v", err)
	}
}
