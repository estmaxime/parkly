package application

import (
	"context"
	"fmt"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"

	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/google/uuid"
)

type ParkingRepository interface {
	CreateParking(ctx context.Context, parking *aggregate.Parking) error
	GetParkingByID(ctx context.Context, id uuid.UUID) (*aggregate.Parking, error)
	ListExploreParking(ctx context.Context, filter *dto.ExploreParkingFilter, limit, offset uint64) ([]*dto.ExploreParking, error)
	ListParking(ctx context.Context, filter *dto.ExploreParkingFilter, limit, offset uint64) ([]*aggregate.Parking, error)
	UpdateParking(ctx context.Context, parking *aggregate.Parking) error
	DeleteParkingByOwner(ctx context.Context, ownerID uuid.UUID) error
	DeleteParking(ctx context.Context, id uuid.UUID) error
}

type ParkingCache interface {
	// Single-parking cache (by ID).
	SetParking(ctx context.Context, parking *aggregate.Parking) error
	GetParkingByID(ctx context.Context, id uuid.UUID) (*aggregate.Parking, error)
	// InvalidateParking atomically evicts the by-ID entry, the owner list, and the explore list.
	InvalidateParking(ctx context.Context, id uuid.UUID, ownerID uuid.UUID) error

	// Owner-scoped listing cache.
	SetParkingList(ctx context.Context, ownerID uuid.UUID, parkings []*dto.ExploreParking) error
	GetParkingList(ctx context.Context, ownerID uuid.UUID) ([]*dto.ExploreParking, error)
	DeleteParkingList(ctx context.Context, ownerID uuid.UUID) error

	// Global explore list (unfiltered first page only).
	SetExploreList(ctx context.Context, parkings []*dto.ExploreParking) error
	GetExploreList(ctx context.Context) ([]*dto.ExploreParking, error)
	DeleteExploreList(ctx context.Context) error
}

type parkingService struct {
	repo  ParkingRepository
	cache ParkingCache
}

func NewParkingService(
	repo ParkingRepository,
	cache ParkingCache,
) *parkingService {
	return &parkingService{
		repo:  repo,
		cache: cache}
}

func (s *parkingService) ExploreList(ctx context.Context, f *dto.ExploreParkingFilter, limit uint64, offset uint64) ([]*dto.ExploreParking, error) {
	const op = "application.ParkingService.ExploreList"

	// Cache only the canonical unfiltered first page. Any filter or pagination beyond page 1
	// is dynamic — skip cache to avoid incorrect results.
	useCache := f == nil && offset == 0
	if useCache {
		if cached, err := s.cache.GetExploreList(ctx); err == nil {
			return cached, nil
		}
	}

	parkings, err := s.repo.ListExploreParking(ctx, f, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if useCache {
		_ = s.cache.SetExploreList(ctx, parkings)
	}

	return parkings, nil
}

func (s *parkingService) CreateListing(ctx context.Context, ownerID uuid.UUID, in dto.CreateListingInput) (*aggregate.Parking, error) {
	spotType, err := entity.NewSpotTypeFromString(in.SpotType)
	if err != nil {
		return nil, errs.ErrInvalidSpotType("invalid spot type: " + in.SpotType)
	}

	vehicleSize, err := entity.NewVehicleSizeFromString(in.MaxVehicleSize)
	if err != nil {
		return nil, errs.ErrInvalidVehicleSize("invalid vehicle size name: " + in.MaxVehicleSize)
	}

	location, err := entity.NewLocation(in.Location.Address, in.Location.Latitude, in.Location.Longitude)
	if err != nil {
		return nil, errs.ErrInvalidLocation("invalid location: " + err.Error())
	}

	var overnightRemovalTime *time.Time
	if in.Rules.OvernightRemovalTime != nil {
		var t time.Time
		t, err = time.Parse(time.RFC3339, *in.Rules.OvernightRemovalTime)
		if err != nil {
			return nil, errs.ErrInvalidOvernightRemovalTime("invalid overnight removal time, expected RFC3339: " + err.Error())
		}
		overnightRemovalTime = &t
	}

	rules, err := entity.NewAccessRules(
		in.Rules.NoOvernightParking,
		in.Rules.RequiresCallBeforeArrival,
		in.Rules.RequiresEntryCode,
		in.Rules.EntryInstructions,
		in.Rules.CallBeforeArrivalMinutes,
		in.Rules.EntryCode,
		overnightRemovalTime,
	)
	if err != nil {
		return nil, errs.ErrValidationFailed("invalid access rules: " + err.Error())
	}

	rate, err := entity.NewParkingRates(in.Pricing.MinimumBookingDurationHours, in.Pricing.HourlyRate, in.Pricing.DailyRate)
	if err != nil {
		return nil, errs.ErrInvalidParkingPricing("invalid pricing: " + err.Error())
	}

	p, err := aggregate.NewParking(
		entity.UserID(ownerID), in.Title, in.Description, spotType, vehicleSize, &location, rules, rate,
	)
	if err != nil {
		return nil, errs.ErrValidationFailed(err.Error())
	}

	if err = s.repo.CreateParking(ctx, p); err != nil {
		return nil, errs.MapRepoError(err)
	}

	_ = s.cache.DeleteParkingList(ctx, ownerID)
	_ = s.cache.DeleteExploreList(ctx)

	return p, nil
}

func (s *parkingService) GetSpot(ctx context.Context, parkingID uuid.UUID) (*aggregate.Parking, error) {
	p, err := s.cachedParking(ctx, parkingID)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (s *parkingService) ListSpots(ctx context.Context, ownerID uuid.UUID, limit, offset uint64) ([]*dto.ExploreParking, error) {
	// Cache only the first page — subsequent pages hit DB directly.
	if offset == 0 {
		if cached, err := s.cache.GetParkingList(ctx, ownerID); err == nil {
			return cached, nil
		}
	}

	filter := &dto.ExploreParkingFilter{OwnerID: &ownerID}
	parkings, err := s.repo.ListExploreParking(ctx, filter, limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	if offset == 0 {
		_ = s.cache.SetParkingList(ctx, ownerID, parkings)
	}
	return parkings, nil
}

func (s *parkingService) UpdateSpotDetails(ctx context.Context, ownerID, parkingID uuid.UUID, in dto.UpdateDetailsInput) error {
	p, err := s.ownerParking(ctx, ownerID, parkingID)
	if err != nil {
		return err
	}

	if in.SpotType != nil {
		var spotType entity.SpotType
		spotType, err = entity.NewSpotTypeFromString(*in.SpotType)
		if err != nil {
			return errs.ErrInvalidSpotType("invalid spot type")
		}
		p.SpotType = spotType
	}

	if in.Description != nil {
		p.Description = in.Description
	}

	if in.Title != nil && len(*in.Title) > 0 {
		p.Title = *in.Title
	}

	if in.MaxVehicleSize != nil {
		var vehicleSize entity.VehicleSize
		vehicleSize, err = entity.NewVehicleSizeFromString(*in.MaxVehicleSize)
		if err != nil {
			return errs.ErrInvalidVehicleSize("invalid vehicle size name")
		}
		p.MaxVehicleSize = vehicleSize
	}

	p.UpdatedAt = time.Now()
	if err = s.repo.UpdateParking(ctx, p); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.InvalidateParking(ctx, parkingID, ownerID)

	return nil
}

func (s *parkingService) UpdateLocation(ctx context.Context, ownerID, parkingID uuid.UUID, in dto.LocationInput) error {
	p, err := s.ownerParking(ctx, ownerID, parkingID)
	if err != nil {
		return err
	}

	loc, err := entity.NewLocation(in.Address, in.Latitude, in.Longitude)
	if err != nil {
		return errs.ErrInvalidLocation("invalid location: " + err.Error())
	}

	p.Location = &loc
	p.UpdatedAt = time.Now()
	if err = s.repo.UpdateParking(ctx, p); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.InvalidateParking(ctx, parkingID, ownerID)

	return nil
}

func (s *parkingService) UpdatePricing(ctx context.Context, ownerID, parkingID uuid.UUID, in dto.UpdatePricingInput) error {
	p, err := s.ownerParking(ctx, ownerID, parkingID)
	if err != nil {
		return err
	}

	if in.HourlyRate != nil {
		if *in.HourlyRate <= 0 {
			return errs.ErrPriceNotPositive("hourly rate must be positive")
		}
		p.Rate.HourlyRate = utils.Float64Ptr(*in.HourlyRate)
	}
	if in.DailyRate != nil {
		if *in.DailyRate <= 0 {
			return errs.ErrPriceNotPositive("daily rate must be positive")
		}
		p.Rate.DailyRate = utils.Float64Ptr(*in.DailyRate)
	}
	if in.MinimumBookingDurationHours != nil {
		p.Rate.MinimumBookingDurationHours = *in.MinimumBookingDurationHours
	}

	p.UpdatedAt = time.Now()
	if err = s.repo.UpdateParking(ctx, p); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.InvalidateParking(ctx, parkingID, ownerID)

	return nil
}

func (s *parkingService) UpdateRules(ctx context.Context, ownerID, parkingID uuid.UUID, in dto.UpdateRulesInput) error {
	p, err := s.ownerParking(ctx, ownerID, parkingID)
	if err != nil {
		return err
	}

	requiresEntryCode := p.Rules.RequiresEntryCode
	entryCode := p.Rules.EntryCode
	noOvernightParking := p.Rules.NoOvernightParking
	overnightRemovalTime := p.Rules.OvernightRemovalTime
	requiresCallBeforeArrival := p.Rules.RequiresCallBeforeArrival
	callBeforeArrivalMinutes := p.Rules.CallBeforeArrivalMinutes
	entryInstructions := p.Rules.EntryInstructions

	if in.RequiresEntryCode != nil {
		requiresEntryCode = *in.RequiresEntryCode
	}

	if in.OvernightRemovalTime != nil {
		t, parseErr := time.Parse("15:04", *in.OvernightRemovalTime)
		if parseErr != nil {
			return errs.ErrInvalidOvernightRemovalTime("invalid overnight removal time, expected format HH:mm: " + parseErr.Error())
		}
		overnightRemovalTime = &t
	}

	if in.NoOvernightParking != nil {
		noOvernightParking = *in.NoOvernightParking
	}

	if in.RequiresCallBeforeArrival != nil {
		requiresCallBeforeArrival = *in.RequiresCallBeforeArrival
	}
	if in.CallBeforeArrivalMinutes != nil {
		v := *in.CallBeforeArrivalMinutes
		callBeforeArrivalMinutes = &v
	}
	if in.EntryInstructions != nil {
		entryInstructions = utils.ToStringPtr(*in.EntryInstructions)
	}
	if in.EntryCode != nil {
		entryCode = utils.ToStringPtr(*in.EntryCode)
	}

	newRules, err := entity.NewAccessRules(
		noOvernightParking,
		requiresCallBeforeArrival,
		requiresEntryCode,
		entryInstructions,
		callBeforeArrivalMinutes,
		entryCode,
		overnightRemovalTime,
	)

	p.Rules = newRules
	p.UpdatedAt = time.Now()
	if err = s.repo.UpdateParking(ctx, p); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.InvalidateParking(ctx, parkingID, ownerID)

	return nil
}

func (s *parkingService) DeleteParking(ctx context.Context, ownerID, parkingID uuid.UUID) error {
	p, err := s.ownerParking(ctx, ownerID, parkingID)
	if err != nil {
		return err
	}
	if err = s.repo.DeleteParking(ctx, p.ID.UUID()); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.InvalidateParking(ctx, p.ID.UUID(), ownerID)

	return nil
}

// cachedParking tries cache first, falls back to DB, populates cache on miss.
func (s *parkingService) cachedParking(ctx context.Context, id uuid.UUID) (*aggregate.Parking, error) {
	if cached, err := s.cache.GetParkingByID(ctx, id); err == nil {
		return cached, nil
	}

	p, err := s.repo.GetParkingByID(ctx, id)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	_ = s.cache.SetParking(ctx, p)
	return p, nil
}

func (s *parkingService) ownerParking(ctx context.Context, ownerID, parkingID uuid.UUID) (*aggregate.Parking, error) {
	p, err := s.cachedParking(ctx, parkingID)
	if err != nil {
		return nil, err
	}
	if p.OwnerID.UUID() != ownerID {
		return nil, errs.ErrNotOwner("user does not own this parking spot")
	}
	return p, nil
}
