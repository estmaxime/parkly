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
)

func TestReviewRepository_SetGetDelete(t *testing.T) {
	t.Parallel()

	repo := redis.NewReviewRepository(newTestRedisClient(t))
	ctx := context.Background()
	text := "Nice"
	review := &aggregate.Review{
		ID:          entity.ReviewID(uuid.New()),
		ParkingID:   entity.ParkingID(uuid.New()),
		UserID:      entity.UserID(uuid.New()),
		Rating:      5,
		Description: &text,
		Perks:       entity.ParkingPerks{Safe: true},
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	if err := repo.SetReview(ctx, review); err != nil {
		t.Fatalf("SetReview: %v", err)
	}

	got, err := repo.GetReviewByID(ctx, review.ID.UUID())
	if err != nil {
		t.Fatalf("GetReviewByID: %v", err)
	}

	if got.Rating != review.Rating || got.Description == nil || *got.Description != text || !got.Perks.Safe {
		t.Errorf("review mismatch: %+v", got)
	}

	if err := repo.DeleteReview(ctx, review.ID.UUID()); err != nil {
		t.Fatalf("DeleteReview: %v", err)
	}

	if _, err := repo.GetReviewByID(ctx, review.ID.UUID()); !errors.Is(err, cache.ErrNotFound) {
		t.Errorf("expected ErrNotFound after delete, got: %v", err)
	}
}
