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
	reviewKeyPrefix        = "review:"
	reviewsByParkingPrefix = "reviews:parking:"
)

type ReviewRepository struct {
	rds *pkgredis.RedisClient
	ttl time.Duration
}

func NewReviewRepository(rds *pkgredis.RedisClient, ttl time.Duration) *ReviewRepository {
	return &ReviewRepository{rds: rds, ttl: ttl}
}

func (r *ReviewRepository) SetReview(ctx context.Context, review *aggregates.Review) error {
	const op = "redis.(ReviewRepository).SetReview"
	if err := r.rds.SetJSON(ctx, reviewKeyPrefix+review.ID.String(), review, r.ttl); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *ReviewRepository) GetReviewByID(ctx context.Context, id uuid.UUID) (*aggregates.Review, error) {
	const op = "redis.(ReviewRepository).GetReviewByID"
	var review aggregates.Review
	if err := r.rds.GetJSON(ctx, reviewKeyPrefix+id.String(), &review); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return &review, nil
}

func (r *ReviewRepository) DeleteReview(ctx context.Context, id uuid.UUID) error {
	const op = "redis.(ReviewRepository).DeleteReview"
	if err := r.rds.Delete(ctx, reviewKeyPrefix+id.String()); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *ReviewRepository) SetReviewsByParkingID(ctx context.Context, parkingID uuid.UUID, reviews []*aggregates.Review) error {
	const op = "redis.(ReviewRepository).SetReviewsByParkingID"
	if err := r.rds.SetJSON(ctx, reviewsByParkingPrefix+parkingID.String(), reviews, r.ttl); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *ReviewRepository) GetReviewsByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregates.Review, error) {
	const op = "redis.(ReviewRepository).GetReviewsByParkingID"
	var reviews []*aggregates.Review
	if err := r.rds.GetJSON(ctx, reviewsByParkingPrefix+parkingID.String(), &reviews); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return reviews, nil
}

func (r *ReviewRepository) DeleteReviewsByParkingID(ctx context.Context, parkingID uuid.UUID) error {
	const op = "redis.(ReviewRepository).DeleteReviewsByParkingID"
	if err := r.rds.Delete(ctx, reviewsByParkingPrefix+parkingID.String()); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// InvalidateReview evicts the single-review entry and the parking's review list in one DEL call.
func (r *ReviewRepository) InvalidateReview(ctx context.Context, reviewID uuid.UUID, parkingID uuid.UUID) error {
	const op = "redis.(ReviewRepository).InvalidateReview"
	keys := []string{
		reviewKeyPrefix + reviewID.String(),
		reviewsByParkingPrefix + parkingID.String(),
	}
	if err := r.rds.Delete(ctx, keys...); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}
