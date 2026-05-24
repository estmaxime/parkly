package redis_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/redis"
	pkgredis "github.com/PureTeamLead/parkly/pkg/cache/redis"
)

func newTestReview() *aggregate.Review {
	now := time.Now().UTC()
	desc := "nice spot"
	return &aggregate.Review{
		ID:          entity.ReviewID(uuid.New()),
		ParkingID:   entity.ParkingID(uuid.New()),
		UserID:      entity.UserID(uuid.New()),
		Rating:      4,
		Description: &desc,
		Perks:       entity.ParkingPerks{EasyAccess: true, Clean: true},
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func TestReviewRepository_SetAndGetReview(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewReviewRepository(cl)
	ctx := context.Background()

	review := newTestReview()

	if err := repo.SetReview(ctx, review); err != nil {
		t.Fatalf("SetReview: %v", err)
	}

	got, err := repo.GetReviewByID(ctx, uuid.UUID(review.ID))
	if err != nil {
		t.Fatalf("GetReviewByID: %v", err)
	}
	if got.Rating != review.Rating {
		t.Errorf("Rating mismatch: want %v got %v", review.Rating, got.Rating)
	}
}

func TestReviewRepository_DeleteReview(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewReviewRepository(cl)
	ctx := context.Background()

	review := newTestReview()

	if err := repo.SetReview(ctx, review); err != nil {
		t.Fatalf("SetReview: %v", err)
	}
	if err := repo.DeleteReview(ctx, uuid.UUID(review.ID)); err != nil {
		t.Fatalf("DeleteReview: %v", err)
	}

	_, err := repo.GetReviewByID(ctx, uuid.UUID(review.ID))
	if !errors.Is(err, pkgredis.ErrNotFound) {
		t.Errorf("expected ErrNotFound after delete, got: %v", err)
	}
}

func TestReviewRepository_GetReviewByID_NotFound(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewReviewRepository(cl)
	ctx := context.Background()

	_, err := repo.GetReviewByID(ctx, uuid.New())
	if !errors.Is(err, pkgredis.ErrNotFound) {
		t.Errorf("expected ErrNotFound for missing key, got: %v", err)
	}
}

func TestReviewRepository_SetAndGetReviewsByParkingID(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewReviewRepository(cl)
	ctx := context.Background()

	parkingID := uuid.New()
	reviews := []*aggregate.Review{newTestReview(), newTestReview()}

	if err := repo.SetReviewsByParkingID(ctx, parkingID, reviews); err != nil {
		t.Fatalf("SetReviewsByParkingID: %v", err)
	}

	got, err := repo.GetReviewsByParkingID(ctx, parkingID)
	if err != nil {
		t.Fatalf("GetReviewsByParkingID: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("expected 2 reviews, got %d", len(got))
	}
}
