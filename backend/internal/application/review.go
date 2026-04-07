package application

import (
	"context"

	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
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

type BookingChecker interface {
	ExistsByUserAndParking(ctx context.Context, userID, parkingID uuid.UUID) (bool, error)
}

type reviewService struct {
	repo           ReviewRepository
	cache          ReviewCache
	bookingChecker BookingChecker
}

func NewReviewService(repo ReviewRepository, cache ReviewCache, bookingChecker BookingChecker) *reviewService {
	return &reviewService{repo: repo, cache: cache, bookingChecker: bookingChecker}
}

func (s *reviewService) CreateReview(ctx context.Context, parkingID, userID uuid.UUID, rating int, reviewText *string, perks entity.ParkingPerks) (*aggregate.Review, error) {
	booked, err := s.bookingChecker.ExistsByUserAndParking(ctx, userID, parkingID)
	if err != nil {
		return nil, errs.ErrInternal("failed to verify booking history", err)
	}
	if !booked {
		return nil, errs.ErrNotOwner("you must have a completed booking for this parking to leave a review")
	}

	var opts []aggregate.ReviewOpt
	if reviewText != nil {
		opts = append(opts, aggregate.ReviewWithDescription(*reviewText))
	}

	review, err := aggregate.NewReview(
		entity.ParkingID(parkingID),
		entity.UserID(userID),
		rating,
		perks,
		opts...,
	)
	if err != nil {
		return nil, errs.NewAppError("invalid review payload", errs.ErrorValidationFailed, err)
	}

	if _, err = s.repo.Create(ctx, review); err != nil {
		return nil, errs.MapRepoError(err)
	}

	_ = s.cache.SetReview(ctx, review)
	_ = s.cache.DeleteReviewsByParkingID(ctx, parkingID)
	return review, nil
}

func (s *reviewService) GetReviewByID(ctx context.Context, id uuid.UUID) (*aggregate.Review, error) {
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

func (s *reviewService) GetReviewsByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.Review, error) {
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

func (s *reviewService) DeleteReview(ctx context.Context, reviewID, requestingUserID uuid.UUID, requestingUserRole string) error {
	review, err := s.GetReviewByID(ctx, reviewID)
	if err != nil {
		return err
	}

	if review.UserID.UUID() != requestingUserID && requestingUserRole != string(entity.AdminRole) {
		return errs.ErrNotOwner("you are not authorized to delete this review")
	}

	if err = s.repo.Delete(ctx, reviewID); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.InvalidateReview(ctx, reviewID, review.ParkingID.UUID())
	return nil
}
