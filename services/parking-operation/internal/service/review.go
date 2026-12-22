package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/errs"
)

// ReviewRepository stores reviews.
type ReviewRepository interface {
	Create(ctx context.Context, review *aggregate.Review) error
	GetByID(ctx context.Context, id uuid.UUID) (*aggregate.Review, error)
	// ListByParkingID returns one page of a listing's reviews, newest first.
	ListByParkingID(ctx context.Context, parkingID uuid.UUID, limit, offset uint64) ([]*aggregate.Review, error)
	Delete(ctx context.Context, id uuid.UUID) error
	// Rating returns what the listing's reviews add up to.
	Rating(ctx context.Context, parkingID uuid.UUID) (*dto.Rating, error)
}

// ReviewCache caches single reviews.
type ReviewCache interface {
	GetReviewByID(ctx context.Context, id uuid.UUID) (*aggregate.Review, error)
	SetReview(ctx context.Context, review *aggregate.Review) error
	DeleteReview(ctx context.Context, id uuid.UUID) error
}

// ParkingInvalidatorCache evicts a cached listing, whose rating changes with its reviews.
type ParkingInvalidatorCache interface {
	InvalidateParking(ctx context.Context, id uuid.UUID) error
}

// ReviewService manages drivers' reviews of listings.
type ReviewService struct {
	tx                 Transactor
	events             EventPublisher
	repo               ReviewRepository
	cache              ReviewCache
	parkingInvalidator ParkingInvalidatorCache
	parkings           ParkingReader
}

// NewReviewService returns a ReviewService. parkings is used to check that a
// listing exists before its reviews are read or written.
func NewReviewService(
	tx Transactor,
	events EventPublisher,
	repo ReviewRepository,
	cache ReviewCache,
	parkingInvalidator ParkingInvalidatorCache,
	parkings ParkingReader,
) *ReviewService {
	return &ReviewService{
		tx:                 tx,
		events:             events,
		repo:               repo,
		cache:              cache,
		parkingInvalidator: parkingInvalidator,
		parkings:           parkings,
	}
}

// CreateReview stores userID's review of a listing. Each user reviews a listing once.
func (s *ReviewService) CreateReview(
	ctx context.Context,
	userID, parkingID uuid.UUID,
	in dto.CreateReviewInput,
) (*aggregate.Review, error) {
	if _, err := s.parkings.GetParkingByID(ctx, parkingID); err != nil {
		return nil, asAppError(err)
	}

	review, err := aggregate.NewReview(entity.ParkingID(parkingID), entity.UserID(userID), in.Text, in.Rating, in.Perks)
	if err != nil {
		return nil, errs.ErrValidationFailed("invalid review: "+innermost(err), err)
	}

	err = s.changeReviews(ctx, parkingID, func(ctx context.Context) error {
		return s.repo.Create(ctx, review) //nolint:wrapcheck // changeReviews maps it
	})
	if err != nil {
		return nil, err
	}

	bestEffort(ctx, "invalidate parking", s.parkingInvalidator.InvalidateParking(ctx, parkingID))

	return review, nil
}

// GetReview returns one review.
func (s *ReviewService) GetReview(ctx context.Context, id uuid.UUID) (*aggregate.Review, error) {
	if cached, err := s.cache.GetReviewByID(ctx, id); err == nil {
		return cached, nil
	}

	review, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	bestEffort(ctx, "set review", s.cache.SetReview(ctx, review))

	return review, nil
}

// ListParkingReviews returns one page of a listing's reviews, newest first.
func (s *ReviewService) ListParkingReviews(
	ctx context.Context,
	parkingID uuid.UUID,
	limit, offset uint64,
) ([]*aggregate.Review, error) {
	if _, err := s.parkings.GetParkingByID(ctx, parkingID); err != nil {
		return nil, asAppError(err)
	}

	reviews, err := s.repo.ListByParkingID(ctx, parkingID, limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	return reviews, nil
}

// DeleteReview deletes a review. Only its author or an admin may delete it.
func (s *ReviewService) DeleteReview(ctx context.Context, caller Caller, id uuid.UUID) error {
	review, err := s.GetReview(ctx, id)
	if err != nil {
		return err
	}

	if !caller.IsAdmin() && review.UserID.UUID() != caller.UserID {
		return errs.ErrNotOwner("only the review's author or an admin can delete it")
	}

	err = s.changeReviews(ctx, review.ParkingID.UUID(), func(ctx context.Context) error {
		return s.repo.Delete(ctx, id) //nolint:wrapcheck // changeReviews maps it
	})
	if err != nil {
		return err
	}

	bestEffort(ctx, "delete review", s.cache.DeleteReview(ctx, id))
	bestEffort(ctx, "invalidate parking", s.parkingInvalidator.InvalidateParking(ctx, review.ParkingID.UUID()))

	return nil
}

// changeReviews runs write, which adds or deletes a review of the listing, and publishes the
// listing's new rating, in one transaction. Two reviews at the same moment don't see each other,
// so the rating may miss one of them until the next review: that is accepted.
func (s *ReviewService) changeReviews(
	ctx context.Context, parkingID uuid.UUID, write func(ctx context.Context) error,
) error {
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := write(ctx); err != nil {
			return err
		}

		rating, err := s.repo.Rating(ctx, parkingID)
		if err != nil {
			return err //nolint:wrapcheck // mapped below
		}

		return s.events.ListingRatingChanged(ctx, parkingID, rating) //nolint:wrapcheck // mapped below
	})
	if err != nil {
		return errs.MapRepoError(err)
	}

	return nil
}
