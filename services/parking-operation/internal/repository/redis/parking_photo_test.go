package redis_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	cache "github.com/estmaxime/parkly/services/shared/cache/redis"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/repository/redis"
)

func newTestParkingPhoto(parkingID uuid.UUID) *aggregate.ParkingPhoto {
	return &aggregate.ParkingPhoto{
		ID:        uuid.New(),
		ParkingID: entity.ParkingID(parkingID),
		Photo:     &entity.Photo{ID: uuid.New(), ContentType: "image/jpeg", StorageKey: "parkings/p/test.jpg"},
		SortOrder: 1,
		IsCover:   true,
	}
}

func TestParkingPhotoRepository_SetAndGetPhoto(t *testing.T) {
	t.Parallel()

	repo := redis.NewParkingPhotoRepository(newTestRedisClient(t))
	ctx := context.Background()
	photo := newTestParkingPhoto(uuid.New())

	if err := repo.SetPhoto(ctx, photo); err != nil {
		t.Fatalf("SetPhoto: %v", err)
	}

	got, err := repo.GetPhotoByID(ctx, photo.ID)
	if err != nil {
		t.Fatalf("GetPhotoByID: %v", err)
	}

	if got.ID != photo.ID || got.IsCover != photo.IsCover || got.Photo.StorageKey != photo.Photo.StorageKey {
		t.Errorf("photo mismatch: want %+v, got %+v", photo, got)
	}
}

func TestParkingPhotoRepository_PhotoList(t *testing.T) {
	t.Parallel()

	repo := redis.NewParkingPhotoRepository(newTestRedisClient(t))
	ctx := context.Background()
	parkingID := uuid.New()
	photos := []*aggregate.ParkingPhoto{newTestParkingPhoto(parkingID), newTestParkingPhoto(parkingID)}

	if err := repo.SetPhotosByParkingID(ctx, parkingID, photos); err != nil {
		t.Fatalf("SetPhotosByParkingID: %v", err)
	}

	got, err := repo.GetPhotosByParkingID(ctx, parkingID)
	if err != nil {
		t.Fatalf("GetPhotosByParkingID: %v", err)
	}

	if len(got) != len(photos) {
		t.Fatalf("want %d photos, got %d", len(photos), len(got))
	}

	if err := repo.DeletePhotosByParkingID(ctx, parkingID); err != nil {
		t.Fatalf("DeletePhotosByParkingID: %v", err)
	}

	if _, err := repo.GetPhotosByParkingID(ctx, parkingID); !errors.Is(err, cache.ErrNotFound) {
		t.Errorf("expected ErrNotFound after delete, got: %v", err)
	}
}

func TestParkingPhotoRepository_InvalidatePhoto(t *testing.T) {
	t.Parallel()

	repo := redis.NewParkingPhotoRepository(newTestRedisClient(t))
	ctx := context.Background()
	parkingID := uuid.New()
	photo := newTestParkingPhoto(parkingID)

	if err := repo.SetPhoto(ctx, photo); err != nil {
		t.Fatalf("SetPhoto: %v", err)
	}

	if err := repo.SetPhotosByParkingID(ctx, parkingID, []*aggregate.ParkingPhoto{photo}); err != nil {
		t.Fatalf("SetPhotosByParkingID: %v", err)
	}

	if err := repo.InvalidatePhoto(ctx, photo.ID, parkingID); err != nil {
		t.Fatalf("InvalidatePhoto: %v", err)
	}

	if _, err := repo.GetPhotoByID(ctx, photo.ID); !errors.Is(err, cache.ErrNotFound) {
		t.Errorf("photo still cached: %v", err)
	}

	if _, err := repo.GetPhotosByParkingID(ctx, parkingID); !errors.Is(err, cache.ErrNotFound) {
		t.Errorf("photo list still cached: %v", err)
	}
}
