package mocks

import (
	"context"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/google/uuid"
)

type FakeReviewService struct {
	CreateReviewFn          func(ctx context.Context, review *aggregate.Review) (uuid.UUID, error)
	GetReviewByIDFn         func(ctx context.Context, id uuid.UUID) (*aggregate.Review, error)
	GetReviewsByParkingIDFn func(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.Review, error)
	DeleteReviewFn          func(ctx context.Context, id uuid.UUID) error
}

func (f *FakeReviewService) CreateReview(ctx context.Context, review *aggregate.Review) (uuid.UUID, error) {
	if f.CreateReviewFn != nil {
		return f.CreateReviewFn(ctx, review)
	}
	return uuid.Nil, nil
}

func (f *FakeReviewService) GetReviewByID(ctx context.Context, id uuid.UUID) (*aggregate.Review, error) {
	if f.GetReviewByIDFn != nil {
		return f.GetReviewByIDFn(ctx, id)
	}
	return nil, nil
}

func (f *FakeReviewService) GetReviewsByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.Review, error) {
	if f.GetReviewsByParkingIDFn != nil {
		return f.GetReviewsByParkingIDFn(ctx, parkingID)
	}
	return nil, nil
}

func (f *FakeReviewService) DeleteReview(ctx context.Context, id uuid.UUID) error {
	if f.DeleteReviewFn != nil {
		return f.DeleteReviewFn(ctx, id)
	}
	return nil
}
