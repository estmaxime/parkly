package redis_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/redis"
	pkgredis "github.com/PureTeamLead/parkly/pkg/cache/redis"
)

func newTestParkingPhoto() *aggregate.ParkingPhoto {
	return &aggregate.ParkingPhoto{
		ID:        uuid.New(),
		ParkingID: entity.ParkingID(uuid.New()),
		Photo: &entity.Photo{
			ID:          uuid.New(),
			ContentType: "image/jpeg",
			StorageKey:  "photos/test.jpg",
		},
		SortOrder: 0,
		IsCover:   true,
	}
}

func TestParkingPhotoRepository_SetAndGetPhoto(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewParkingPhotoRepository(cl)
	ctx := context.Background()

	photo := newTestParkingPhoto()

	if err := repo.SetPhoto(ctx, photo); err != nil {
		t.Fatalf("SetPhoto: %v", err)
	}

	got, err := repo.GetPhotoByID(ctx, photo.ID)
	if err != nil {
		t.Fatalf("GetPhotoByID: %v", err)
	}
	if got.ID != photo.ID {
		t.Errorf("ID mismatch: want %v got %v", photo.ID, got.ID)
	}
	if got.IsCover != photo.IsCover {
		t.Errorf("IsCover mismatch: want %v got %v", photo.IsCover, got.IsCover)
	}
}

func TestParkingPhotoRepository_DeletePhoto(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewParkingPhotoRepository(cl)
	ctx := context.Background()

	photo := newTestParkingPhoto()

	if err := repo.SetPhoto(ctx, photo); err != nil {
		t.Fatalf("SetPhoto: %v", err)
	}
	if err := repo.DeletePhoto(ctx, photo.ID); err != nil {
		t.Fatalf("DeletePhoto: %v", err)
	}

	_, err := repo.GetPhotoByID(ctx, photo.ID)
	if !errors.Is(err, pkgredis.ErrNotFound) {
		t.Errorf("expected ErrNotFound after delete, got: %v", err)
	}
}

func TestParkingPhotoRepository_GetPhotoByID_NotFound(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewParkingPhotoRepository(cl)
	ctx := context.Background()

	_, err := repo.GetPhotoByID(ctx, uuid.New())
	if !errors.Is(err, pkgredis.ErrNotFound) {
		t.Errorf("expected ErrNotFound for missing key, got: %v", err)
	}
}

func TestParkingPhotoRepository_SetAndGetPhotosByParkingID(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewParkingPhotoRepository(cl)
	ctx := context.Background()

	parkingID := uuid.New()
	photos := []*aggregate.ParkingPhoto{newTestParkingPhoto(), newTestParkingPhoto()}

	if err := repo.SetPhotosByParkingID(ctx, parkingID, photos); err != nil {
		t.Fatalf("SetPhotosByParkingID: %v", err)
	}

	got, err := repo.GetPhotosByParkingID(ctx, parkingID)
	if err != nil {
		t.Fatalf("GetPhotosByParkingID: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("expected 2 photos, got %d", len(got))
	}
}
