package mocks

import (
	"context"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/google/uuid"
)

type FakeReviewRepo struct {
	CreateFn         func(ctx context.Context, review *aggregate.Review) (uuid.UUID, error)
	GetByIDFn        func(ctx context.Context, id uuid.UUID) (*aggregate.Review, error)
	GetByParkingIDFn func(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.Review, error)
	DeleteFn         func(ctx context.Context, id uuid.UUID) error
}

func (f *FakeReviewRepo) Create(ctx context.Context, review *aggregate.Review) (uuid.UUID, error) {
	if f.CreateFn != nil {
		return f.CreateFn(ctx, review)
	}
	return uuid.Nil, nil
}

func (f *FakeReviewRepo) GetByID(ctx context.Context, id uuid.UUID) (*aggregate.Review, error) {
	if f.GetByIDFn != nil {
		return f.GetByIDFn(ctx, id)
	}
	return nil, nil
}

func (f *FakeReviewRepo) GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.Review, error) {
	if f.GetByParkingIDFn != nil {
		return f.GetByParkingIDFn(ctx, parkingID)
	}
	return nil, nil
}

func (f *FakeReviewRepo) Delete(ctx context.Context, id uuid.UUID) error {
	if f.DeleteFn != nil {
		return f.DeleteFn(ctx, id)
	}
	return nil
}

type FakeReviewCache struct {
	GetReviewByIDFn            func(ctx context.Context, id uuid.UUID) (*aggregate.Review, error)
	SetReviewFn                func(ctx context.Context, review *aggregate.Review) error
	GetReviewsByParkingIDFn    func(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.Review, error)
	SetReviewsByParkingIDFn    func(ctx context.Context, parkingID uuid.UUID, reviews []*aggregate.Review) error
	DeleteReviewsByParkingIDFn func(ctx context.Context, parkingID uuid.UUID) error
	InvalidateReviewFn         func(ctx context.Context, reviewID uuid.UUID, parkingID uuid.UUID) error
}

func (f *FakeReviewCache) GetReviewByID(ctx context.Context, id uuid.UUID) (*aggregate.Review, error) {
	if f.GetReviewByIDFn != nil {
		return f.GetReviewByIDFn(ctx, id)
	}
	return nil, errCacheMiss
}

func (f *FakeReviewCache) SetReview(ctx context.Context, review *aggregate.Review) error {
	if f.SetReviewFn != nil {
		return f.SetReviewFn(ctx, review)
	}
	return nil
}

func (f *FakeReviewCache) GetReviewsByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.Review, error) {
	if f.GetReviewsByParkingIDFn != nil {
		return f.GetReviewsByParkingIDFn(ctx, parkingID)
	}
	return nil, errCacheMiss
}

func (f *FakeReviewCache) SetReviewsByParkingID(ctx context.Context, parkingID uuid.UUID, reviews []*aggregate.Review) error {
	if f.SetReviewsByParkingIDFn != nil {
		return f.SetReviewsByParkingIDFn(ctx, parkingID, reviews)
	}
	return nil
}

func (f *FakeReviewCache) DeleteReviewsByParkingID(ctx context.Context, parkingID uuid.UUID) error {
	if f.DeleteReviewsByParkingIDFn != nil {
		return f.DeleteReviewsByParkingIDFn(ctx, parkingID)
	}
	return nil
}

func (f *FakeReviewCache) InvalidateReview(ctx context.Context, reviewID uuid.UUID, parkingID uuid.UUID) error {
	if f.InvalidateReviewFn != nil {
		return f.InvalidateReviewFn(ctx, reviewID, parkingID)
	}
	return nil
}

type FakeReviewParkingInvalidator struct {
	InvalidateParkingFn func(ctx context.Context, id uuid.UUID, ownerID uuid.UUID) error
}

func (f *FakeReviewParkingInvalidator) InvalidateParking(ctx context.Context, id uuid.UUID, ownerID uuid.UUID) error {
	if f.InvalidateParkingFn != nil {
		return f.InvalidateParkingFn(ctx, id, ownerID)
	}
	return nil
}
