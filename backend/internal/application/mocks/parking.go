package mocks

import (
	"context"
	"fmt"
	"time"

	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/google/uuid"
)

var errCacheMiss = fmt.Errorf("cache miss")

type FakeParkingRepo struct {
	CreateParkingFn              func(ctx context.Context, p *aggregate.Parking) error
	GetParkingByIDFn             func(ctx context.Context, id uuid.UUID) (*dto.Parking, error)
	ListExploreParkingFn         func(ctx context.Context, filter *dto.ExploreParkingFilter, limit, offset uint64) ([]*dto.ExploreParking, error)
	ListParkingFn                func(ctx context.Context, ownerID uuid.UUID, limit, offset uint64) ([]*dto.Parking, error)
	CountParkingsFn              func(ctx context.Context) (int64, error)
	UpdateParkingFn              func(ctx context.Context, p *aggregate.Parking) error
	DeleteParkingByOwnerFn       func(ctx context.Context, ownerID uuid.UUID) error
	DeleteParkingFn              func(ctx context.Context, id uuid.UUID) error
	GetBookedParkingIDsInRangeFn func(ctx context.Context, start, end time.Time) ([]uuid.UUID, error)
}

func (f *FakeParkingRepo) CreateParking(ctx context.Context, p *aggregate.Parking) error {
	if f.CreateParkingFn != nil {
		return f.CreateParkingFn(ctx, p)
	}
	return nil
}

func (f *FakeParkingRepo) GetParkingByID(ctx context.Context, id uuid.UUID) (*dto.Parking, error) {
	if f.GetParkingByIDFn != nil {
		return f.GetParkingByIDFn(ctx, id)
	}
	return nil, nil
}

func (f *FakeParkingRepo) ListExploreParking(ctx context.Context, filter *dto.ExploreParkingFilter, limit, offset uint64) ([]*dto.ExploreParking, error) {
	if f.ListExploreParkingFn != nil {
		return f.ListExploreParkingFn(ctx, filter, limit, offset)
	}
	return nil, nil
}

func (f *FakeParkingRepo) ListParking(ctx context.Context, ownerID uuid.UUID, limit, offset uint64) ([]*dto.Parking, error) {
	if f.ListParkingFn != nil {
		return f.ListParkingFn(ctx, ownerID, limit, offset)
	}
	return nil, nil
}

func (f *FakeParkingRepo) CountParkings(ctx context.Context) (int64, error) {
	if f.CountParkingsFn != nil {
		return f.CountParkingsFn(ctx)
	}
	return 0, nil
}

func (f *FakeParkingRepo) UpdateParking(ctx context.Context, p *aggregate.Parking) error {
	if f.UpdateParkingFn != nil {
		return f.UpdateParkingFn(ctx, p)
	}
	return nil
}

func (f *FakeParkingRepo) DeleteParkingByOwner(ctx context.Context, ownerID uuid.UUID) error {
	if f.DeleteParkingByOwnerFn != nil {
		return f.DeleteParkingByOwnerFn(ctx, ownerID)
	}
	return nil
}

func (f *FakeParkingRepo) DeleteParking(ctx context.Context, id uuid.UUID) error {
	if f.DeleteParkingFn != nil {
		return f.DeleteParkingFn(ctx, id)
	}
	return nil
}

func (f *FakeParkingRepo) GetBookedParkingIDsInRange(ctx context.Context, start, end time.Time) ([]uuid.UUID, error) {
	if f.GetBookedParkingIDsInRangeFn != nil {
		return f.GetBookedParkingIDsInRangeFn(ctx, start, end)
	}
	return nil, nil
}

type FakeParkingCache struct {
	SetParkingFn        func(ctx context.Context, p *dto.Parking) error
	GetParkingByIDFn    func(ctx context.Context, id uuid.UUID) (*dto.Parking, error)
	InvalidateParkingFn func(ctx context.Context, id uuid.UUID, ownerID uuid.UUID) error

	SetParkingListFn    func(ctx context.Context, ownerID uuid.UUID, parkings []*dto.ExploreParking) error
	GetParkingListFn    func(ctx context.Context, ownerID uuid.UUID) ([]*dto.ExploreParking, error)
	DeleteParkingListFn func(ctx context.Context, ownerID uuid.UUID) error

	SetExploreListFn    func(ctx context.Context, parkings []*dto.ExploreParking) error
	GetExploreListFn    func(ctx context.Context) ([]*dto.ExploreParking, error)
	DeleteExploreListFn func(ctx context.Context) error
}

func (f *FakeParkingCache) SetParking(ctx context.Context, p *dto.Parking) error {
	if f.SetParkingFn != nil {
		return f.SetParkingFn(ctx, p)
	}
	return nil
}

func (f *FakeParkingCache) GetParkingByID(ctx context.Context, id uuid.UUID) (*dto.Parking, error) {
	if f.GetParkingByIDFn != nil {
		return f.GetParkingByIDFn(ctx, id)
	}
	return nil, errCacheMiss
}

func (f *FakeParkingCache) InvalidateParking(ctx context.Context, id uuid.UUID, ownerID uuid.UUID) error {
	if f.InvalidateParkingFn != nil {
		return f.InvalidateParkingFn(ctx, id, ownerID)
	}
	return nil
}

func (f *FakeParkingCache) SetParkingList(ctx context.Context, ownerID uuid.UUID, parkings []*dto.ExploreParking) error {
	if f.SetParkingListFn != nil {
		return f.SetParkingListFn(ctx, ownerID, parkings)
	}
	return nil
}

func (f *FakeParkingCache) GetParkingList(ctx context.Context, ownerID uuid.UUID) ([]*dto.ExploreParking, error) {
	if f.GetParkingListFn != nil {
		return f.GetParkingListFn(ctx, ownerID)
	}
	return nil, errCacheMiss
}

func (f *FakeParkingCache) DeleteParkingList(ctx context.Context, ownerID uuid.UUID) error {
	if f.DeleteParkingListFn != nil {
		return f.DeleteParkingListFn(ctx, ownerID)
	}
	return nil
}

func (f *FakeParkingCache) SetExploreList(ctx context.Context, parkings []*dto.ExploreParking) error {
	if f.SetExploreListFn != nil {
		return f.SetExploreListFn(ctx, parkings)
	}
	return nil
}

func (f *FakeParkingCache) GetExploreList(ctx context.Context) ([]*dto.ExploreParking, error) {
	if f.GetExploreListFn != nil {
		return f.GetExploreListFn(ctx)
	}
	return nil, errCacheMiss
}

func (f *FakeParkingCache) DeleteExploreList(ctx context.Context) error {
	if f.DeleteExploreListFn != nil {
		return f.DeleteExploreListFn(ctx)
	}
	return nil
}
