package mocks

import (
	"context"

	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/google/uuid"
)

type FakeParkingService struct {
	CreateListingFn     func(ctx context.Context, ownerID uuid.UUID, in dto.CreateListingInput) (*aggregate.Parking, error)
	ExploreListFn       func(ctx context.Context, f *dto.ExploreParkingFilter, limit uint64, offset uint64) ([]*dto.ExploreParking, error)
	ListSpotsFn         func(ctx context.Context, ownerID uuid.UUID, limit, offset uint64) ([]*dto.ExploreParking, error)
	ListSpotsDetailsFn  func(ctx context.Context, ownerID uuid.UUID, limit, offset uint64) ([]*dto.Parking, error)
	CountParkingsFn     func(ctx context.Context) (int64, error)
	GetSpotFn           func(ctx context.Context, parkingID uuid.UUID) (*dto.Parking, error)
	UpdateSpotDetailsFn func(ctx context.Context, ownerID, parkingID uuid.UUID, role string, in dto.UpdateDetailsInput) error
	UpdateLocationFn    func(ctx context.Context, ownerID, parkingID uuid.UUID, role string, in dto.LocationInput) error
	UpdatePricingFn     func(ctx context.Context, ownerID, parkingID uuid.UUID, role string, in dto.UpdatePricingInput) error
	UpdateRulesFn       func(ctx context.Context, ownerID, parkingID uuid.UUID, role string, in dto.UpdateRulesInput) error
	DeleteParkingFn     func(ctx context.Context, ownerID, parkingID uuid.UUID, role string) error
}

func (f *FakeParkingService) CreateListing(ctx context.Context, ownerID uuid.UUID, in dto.CreateListingInput) (*aggregate.Parking, error) {
	if f.CreateListingFn != nil {
		return f.CreateListingFn(ctx, ownerID, in)
	}
	return nil, nil
}

func (f *FakeParkingService) ExploreList(ctx context.Context, filter *dto.ExploreParkingFilter, limit uint64, offset uint64) ([]*dto.ExploreParking, error) {
	if f.ExploreListFn != nil {
		return f.ExploreListFn(ctx, filter, limit, offset)
	}
	return nil, nil
}

func (f *FakeParkingService) ListSpots(ctx context.Context, ownerID uuid.UUID, limit, offset uint64) ([]*dto.ExploreParking, error) {
	if f.ListSpotsFn != nil {
		return f.ListSpotsFn(ctx, ownerID, limit, offset)
	}
	return nil, nil
}

func (f *FakeParkingService) ListSpotsDetails(ctx context.Context, ownerID uuid.UUID, limit, offset uint64) ([]*dto.Parking, error) {
	if f.ListSpotsDetailsFn != nil {
		return f.ListSpotsDetailsFn(ctx, ownerID, limit, offset)
	}
	return nil, nil
}

func (f *FakeParkingService) CountParkings(ctx context.Context) (int64, error) {
	if f.CountParkingsFn != nil {
		return f.CountParkingsFn(ctx)
	}
	return 0, nil
}

func (f *FakeParkingService) GetSpot(ctx context.Context, parkingID uuid.UUID) (*dto.Parking, error) {
	if f.GetSpotFn != nil {
		return f.GetSpotFn(ctx, parkingID)
	}
	return nil, nil
}

func (f *FakeParkingService) UpdateSpotDetails(ctx context.Context, ownerID, parkingID uuid.UUID, role string, in dto.UpdateDetailsInput) error {
	if f.UpdateSpotDetailsFn != nil {
		return f.UpdateSpotDetailsFn(ctx, ownerID, parkingID, role, in)
	}
	return nil
}

func (f *FakeParkingService) UpdateLocation(ctx context.Context, ownerID, parkingID uuid.UUID, role string, in dto.LocationInput) error {
	if f.UpdateLocationFn != nil {
		return f.UpdateLocationFn(ctx, ownerID, parkingID, role, in)
	}
	return nil
}

func (f *FakeParkingService) UpdatePricing(ctx context.Context, ownerID, parkingID uuid.UUID, role string, in dto.UpdatePricingInput) error {
	if f.UpdatePricingFn != nil {
		return f.UpdatePricingFn(ctx, ownerID, parkingID, role, in)
	}
	return nil
}

func (f *FakeParkingService) UpdateRules(ctx context.Context, ownerID, parkingID uuid.UUID, role string, in dto.UpdateRulesInput) error {
	if f.UpdateRulesFn != nil {
		return f.UpdateRulesFn(ctx, ownerID, parkingID, role, in)
	}
	return nil
}

func (f *FakeParkingService) DeleteParking(ctx context.Context, ownerID, parkingID uuid.UUID, role string) error {
	if f.DeleteParkingFn != nil {
		return f.DeleteParkingFn(ctx, ownerID, parkingID, role)
	}
	return nil
}
