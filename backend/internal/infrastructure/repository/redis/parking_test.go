package redis_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/redis"
	pkgredis "github.com/PureTeamLead/parkly/pkg/cache/redis"
)

func newTestParkingDTO() *appdto.Parking {
	now := time.Now().UTC()
	return &appdto.Parking{
		Parking: &aggregate.Parking{
			ID:             entity.ParkingID(uuid.New()),
			OwnerID:        entity.UserID(uuid.New()),
			Title:          "Test Parking",
			SpotType:       entity.SpotTypeDriveway,
			MaxVehicleSize: entity.VehicleSizeCompact,
			Rate:           entity.ParkingRate{MinimumBookingDurationHours: 1},
			CreatedAt:      now,
			UpdatedAt:      now,
		},
		Stats: &appdto.ParkingStats{
			TotalBookings: 5,
			RatingAvg:     4.2,
			RatingCount:   3,
		},
	}
}

func TestParkingRepository_SetAndGetParking(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewParkingRepository(cl)
	ctx := context.Background()

	parking := newTestParkingDTO()

	if err := repo.SetParking(ctx, parking); err != nil {
		t.Fatalf("SetParking: %v", err)
	}

	got, err := repo.GetParkingByID(ctx, uuid.UUID(parking.Parking.ID))
	if err != nil {
		t.Fatalf("GetParkingByID: %v", err)
	}
	if got.Parking.Title != parking.Parking.Title {
		t.Errorf("Title mismatch: want %v got %v", parking.Parking.Title, got.Parking.Title)
	}
}

func TestParkingRepository_DeleteParking(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewParkingRepository(cl)
	ctx := context.Background()

	parking := newTestParkingDTO()

	if err := repo.SetParking(ctx, parking); err != nil {
		t.Fatalf("SetParking: %v", err)
	}
	if err := repo.DeleteParking(ctx, uuid.UUID(parking.Parking.ID)); err != nil {
		t.Fatalf("DeleteParking: %v", err)
	}

	_, err := repo.GetParkingByID(ctx, uuid.UUID(parking.Parking.ID))
	if !errors.Is(err, pkgredis.ErrNotFound) {
		t.Errorf("expected ErrNotFound after delete, got: %v", err)
	}
}

func TestParkingRepository_GetParkingByID_NotFound(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewParkingRepository(cl)
	ctx := context.Background()

	_, err := repo.GetParkingByID(ctx, uuid.New())
	if !errors.Is(err, pkgredis.ErrNotFound) {
		t.Errorf("expected ErrNotFound for missing key, got: %v", err)
	}
}

func TestParkingRepository_ExploreList(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewParkingRepository(cl)
	ctx := context.Background()

	// Verify initial miss
	_, err := repo.GetExploreList(ctx)
	if !errors.Is(err, pkgredis.ErrNotFound) {
		t.Errorf("expected ErrNotFound for missing explore list, got: %v", err)
	}

	rate := &entity.ParkingRate{MinimumBookingDurationHours: 1}
	perks := &entity.ParkingPerks{EasyAccess: true}
	stats := &appdto.ParkingStats{TotalBookings: 1, RatingAvg: 4.0, RatingCount: 1}
	list := []*appdto.ExploreParking{}
	ep, err := appdto.NewExploreParking("id1", "Spot A", "Main St", 37.0, -122.0, rate, perks, stats)
	if err != nil {
		t.Fatalf("NewExploreParking: %v", err)
	}
	list = append(list, ep)

	if err = repo.SetExploreList(ctx, list); err != nil {
		t.Fatalf("SetExploreList: %v", err)
	}

	got, err := repo.GetExploreList(ctx)
	if err != nil {
		t.Fatalf("GetExploreList: %v", err)
	}
	if len(got) != 1 {
		t.Errorf("expected 1 explore item, got %d", len(got))
	}
}
