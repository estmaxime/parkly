package application

import (
	"context"
	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"github.com/google/uuid"
)

type ReviewRepository interface {
	Create(ctx context.Context, review *aggregates.Review) (uuid.UUID, error)
	GetByID(ctx context.Context, id uuid.UUID) (*aggregates.Review, error)
	GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregates.Review, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type ReviewService struct {
	repo ReviewRepository
}

func NewReviewService(repo ReviewRepository) *ReviewService {
	return &ReviewService{
		repo: repo,
	}
}

func (s *ReviewService) CreateReview(ctx context.Context, review *aggregates.Review) (uuid.UUID, error) {
	return s.repo.Create(ctx, review)
}

func (s *ReviewService) GetReviewByID(ctx context.Context, id uuid.UUID) (*aggregates.Review, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ReviewService) GetReviewsByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregates.Review, error) {
	return s.repo.GetByParkingID(ctx, parkingID)
}

func (s *ReviewService) DeleteReview(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}
