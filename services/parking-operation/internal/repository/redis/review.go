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

const reviewKeyPrefix = "review:"

var _ service.ReviewCache = (*ReviewRepository)(nil)

// ReviewRepository caches single reviews.
type ReviewRepository struct {
	rds *cache.Client
	ttl time.Duration
}

// NewReviewRepository returns a ReviewRepository on rds.
func NewReviewRepository(rds *cache.Client) *ReviewRepository {
	return &ReviewRepository{rds: rds, ttl: reviewTTL}
}

// SetReview caches a review.
func (r *ReviewRepository) SetReview(ctx context.Context, review *aggregate.Review) error {
	if err := r.rds.SetJSON(ctx, reviewKeyPrefix+review.ID.String(), review, r.ttl); err != nil {
		return fmt.Errorf("cache review: %w", err)
	}

	return nil
}

// GetReviewByID returns a cached review.
func (r *ReviewRepository) GetReviewByID(ctx context.Context, id uuid.UUID) (*aggregate.Review, error) {
	var review aggregate.Review
	if err := r.rds.GetJSON(ctx, reviewKeyPrefix+id.String(), &review); err != nil {
		return nil, fmt.Errorf("get cached review: %w", err)
	}

	return &review, nil
}

// DeleteReview evicts a cached review.
func (r *ReviewRepository) DeleteReview(ctx context.Context, id uuid.UUID) error {
	if err := r.rds.Delete(ctx, reviewKeyPrefix+id.String()); err != nil {
		return fmt.Errorf("evict cached review: %w", err)
	}

	return nil
}
