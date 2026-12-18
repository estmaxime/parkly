package application

import (
	"context"

	"github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/domain/aggregate"
	"github.com/estmaxime/parkly/internal/domain/entity"
	"github.com/google/uuid"
)

type ReviewRepository interface {
	Create(ctx context.Context, review *aggregate.Review) (uuid.UUID, error)
	GetByID(ctx context.Context, id uuid.UUID) (*aggregate.Review, error)
	GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.Review, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type ReviewCache interface {
	GetReviewByID(ctx context.Context, id uuid.UUID) (*aggregate.Review, error)
	SetReview(ctx context.Context, review *aggregate.Review) error
	GetReviewsByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.Review, error)
	SetReviewsByParkingID(ctx context.Context, parkingID uuid.UUID, reviews []*aggregate.Review) error
	DeleteReviewsByParkingID(ctx context.Context, parkingID uuid.UUID) error
	InvalidateReview(ctx context.Context, reviewID uuid.UUID, parkingID uuid.UUID) error
}

type ParkingInvalidatorCache interface {
	InvalidateParking(ctx context.Context, id uuid.UUID, ownerID uuid.UUID) error
}

type ReviewService struct {
	repo               ReviewRepository
	cache              ReviewCache
	parkingInvalidator ParkingInvalidatorCache
	parkings           ParkingReader
}

// NewReviewService builds the service. parkings is used to find a listing's owner, whose
// cached listings (with their ratings) must be evicted when a review is added or deleted.
func NewReviewService(
	repo ReviewRepository,
	cache ReviewCache,
	parkingInvalidator ParkingInvalidatorCache,
	parkings ParkingReader,
) *ReviewService {
	return &ReviewService{repo: repo, cache: cache, parkingInvalidator: parkingInvalidator, parkings: parkings}
}

func (s *ReviewService) CreateReview(ctx context.Context, review *aggregate.Review) (uuid.UUID, error) {
	id, err := s.repo.Create(ctx, review)
	if err != nil {
		return uuid.Nil, errs.MapRepoError(err)
	}
	_ = s.cache.DeleteReviewsByParkingID(ctx, review.ParkingID.UUID())
	s.invalidateParking(ctx, review.ParkingID.UUID())

	return id, nil
}

func (s *ReviewService) GetReviewByID(ctx context.Context, id uuid.UUID) (*aggregate.Review, error) {
	if cached, err := s.cache.GetReviewByID(ctx, id); err == nil {
		return cached, nil
	}
	review, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	_ = s.cache.SetReview(ctx, review)
	return review, nil
}

func (s *ReviewService) GetReviewsByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.Review, error) {
	if cached, err := s.cache.GetReviewsByParkingID(ctx, parkingID); err == nil {
		return cached, nil
	}
	reviews, err := s.repo.GetByParkingID(ctx, parkingID)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	_ = s.cache.SetReviewsByParkingID(ctx, parkingID, reviews)
	return reviews, nil
}

// DeleteReview deletes a review. Only the review's author or an admin may delete it;
// anyone else gets ErrNotOwner.
func (s *ReviewService) DeleteReview(ctx context.Context, userID, id uuid.UUID, role string) error {
	review, err := s.GetReviewByID(ctx, id)
	if err != nil {
		return err
	}

	if role != string(entity.AdminRole) && review.UserID.UUID() != userID {
		return errs.ErrNotOwner("only the review's author or an admin can delete it")
	}

	if err = s.repo.Delete(ctx, id); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.InvalidateReview(ctx, id, review.ParkingID.UUID())
	s.invalidateParking(ctx, review.ParkingID.UUID())

	return nil
}

// invalidateParking evicts the listing's cached entries after its ratings changed: the listing
// itself, the explore list and its owner's list. The owner is looked up, because the owner's
// list is keyed by the owner's ID, not the reviewer's. Like the other cache writes here, this
// is best effort: if the lookup fails, the owner's list is left to expire, and the listing
// and explore entries are still evicted.
func (s *ReviewService) invalidateParking(ctx context.Context, parkingID uuid.UUID) {
	ownerID := uuid.Nil

	if parking, err := s.parkings.GetParkingByID(ctx, parkingID); err == nil {
		ownerID = parking.Parking.OwnerID.UUID()
	}

	_ = s.parkingInvalidator.InvalidateParking(ctx, parkingID, ownerID)
}
