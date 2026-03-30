package application

import (
	"context"

	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"github.com/google/uuid"
)

type ReviewRepository interface {
	Create(ctx context.Context, review *aggregates.Review) (uuid.UUID, error)
	GetByID(ctx context.Context, id uuid.UUID) (*aggregates.Review, error)
	GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregates.Review, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type ReviewCache interface {
	GetReviewByID(ctx context.Context, id uuid.UUID) (*aggregates.Review, error)
	SetReview(ctx context.Context, review *aggregates.Review) error
	GetReviewsByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregates.Review, error)
	SetReviewsByParkingID(ctx context.Context, parkingID uuid.UUID, reviews []*aggregates.Review) error
	DeleteReviewsByParkingID(ctx context.Context, parkingID uuid.UUID) error
	InvalidateReview(ctx context.Context, reviewID uuid.UUID, parkingID uuid.UUID) error
}

type reviewService struct {
	repo  ReviewRepository
	cache ReviewCache
}

func NewReviewService(repo ReviewRepository, cache ReviewCache) *reviewService {
	return &reviewService{repo: repo, cache: cache}
}

func (s *reviewService) CreateReview(ctx context.Context, review *aggregates.Review) (uuid.UUID, error) {
	id, err := s.repo.Create(ctx, review)
	if err != nil {
		return uuid.Nil, errs.MapRepoError(err)
	}
	if s.cache != nil {
		_ = s.cache.DeleteReviewsByParkingID(ctx, review.ParkingID.UUID())
	}
	return id, nil
}

func (s *reviewService) GetReviewByID(ctx context.Context, id uuid.UUID) (*aggregates.Review, error) {
	if s.cache != nil {
		if cached, err := s.cache.GetReviewByID(ctx, id); err == nil {
			return cached, nil
		}
	}
	review, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	if s.cache != nil {
		_ = s.cache.SetReview(ctx, review)
	}
	return review, nil
}

func (s *reviewService) GetReviewsByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregates.Review, error) {
	if s.cache != nil {
		if cached, err := s.cache.GetReviewsByParkingID(ctx, parkingID); err == nil {
			return cached, nil
		}
	}
	reviews, err := s.repo.GetByParkingID(ctx, parkingID)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	if s.cache != nil {
		_ = s.cache.SetReviewsByParkingID(ctx, parkingID, reviews)
	}
	return reviews, nil
}

func (s *reviewService) DeleteReview(ctx context.Context, id uuid.UUID) error {
	review, err := s.GetReviewByID(ctx, id)
	if err != nil {
		return err
	}
	if err = s.repo.Delete(ctx, id); err != nil {
		return errs.MapRepoError(err)
	}

	if s.cache != nil {
		_ = s.cache.InvalidateReview(ctx, id, review.ParkingID.UUID())
	}
	return nil
}
