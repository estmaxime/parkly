package application

//go:generate go run go.uber.org/mock/mockgen -source=review.go -destination=mocks/review.go -package=mocks

import (
	"context"

	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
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
}

func NewReviewService(repo ReviewRepository, cache ReviewCache, parkingInvalidator ParkingInvalidatorCache) *ReviewService {
	return &ReviewService{repo: repo, cache: cache, parkingInvalidator: parkingInvalidator}
}

func (s *ReviewService) CreateReview(ctx context.Context, review *aggregate.Review) (uuid.UUID, error) {
	id, err := s.repo.Create(ctx, review)
	if err != nil {
		return uuid.Nil, errs.MapRepoError(err)
	}
	_ = s.cache.DeleteReviewsByParkingID(ctx, review.ParkingID.UUID())
	_ = s.parkingInvalidator.InvalidateParking(ctx, review.ParkingID.UUID(), review.UserID.UUID())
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

func (s *ReviewService) DeleteReview(ctx context.Context, id uuid.UUID) error {
	review, err := s.GetReviewByID(ctx, id)
	if err != nil {
		return err
	}
	if err = s.repo.Delete(ctx, id); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.InvalidateReview(ctx, id, review.ParkingID.UUID())
	_ = s.parkingInvalidator.InvalidateParking(ctx, review.ParkingID.UUID(), review.UserID.UUID())
	return nil
}
