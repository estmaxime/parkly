package application

import (
	"context"
	"fmt"
	"time"

	"github.com/estmaxime/parkly/internal/domain/aggregate"
	"github.com/estmaxime/parkly/internal/domain/entity"

	"github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/utils"
	"github.com/google/uuid"
)

type ParkingPhotoRepository interface {
	Add(ctx context.Context, photo *aggregate.ParkingPhoto) error
	BulkAdd(ctx context.Context, photos []*aggregate.ParkingPhoto) error
	GetByID(ctx context.Context, id uuid.UUID) (*aggregate.ParkingPhoto, error)
	GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.ParkingPhoto, error)
	Update(ctx context.Context, photo *aggregate.ParkingPhoto) error
	UpdateAll(ctx context.Context, photos []*aggregate.ParkingPhoto) error
	Delete(ctx context.Context, id uuid.UUID) error
	CountByParkingID(ctx context.Context, parkingID uuid.UUID) (int, error)
}

type ParkingRepository interface {
	CreateParking(ctx context.Context, parking *aggregate.Parking) error
	GetParkingByID(ctx context.Context, id uuid.UUID) (*dto.Parking, error)
	ListExploreParking(ctx context.Context, filter *dto.ExploreParkingFilter, limit, offset uint64) ([]*dto.ExploreParking, error)
	ListParking(ctx context.Context, ownerID uuid.UUID, limit, offset uint64) ([]*dto.Parking, error)
	CountParkings(ctx context.Context) (int64, error)
	UpdateParking(ctx context.Context, parking *aggregate.Parking) error
	DeleteParkingByOwner(ctx context.Context, ownerID uuid.UUID) error
	DeleteParking(ctx context.Context, id uuid.UUID) error
}

type ParkingCache interface {
	// Single-parking cache (by ID).
	SetParking(ctx context.Context, parking *dto.Parking) error
	GetParkingByID(ctx context.Context, id uuid.UUID) (*dto.Parking, error)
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

// ParkingAvailabilityRepository is the narrow booking-repo slice that
// ParkingService needs to compute availability. Implemented by BookingRepository.
type ParkingAvailabilityRepository interface {
	GetBookedParkingIDsInRange(ctx context.Context, start, end time.Time) ([]uuid.UUID, error)
}

type ParkingService struct {
	repo        ParkingRepository
	cache       ParkingCache
	bookingRepo ParkingAvailabilityRepository
	photos      ParkingPhotoRepository
}

func NewParkingService(
	repo ParkingRepository,
	cache ParkingCache,
	bookingRepo ParkingAvailabilityRepository,
	photos ParkingPhotoRepository,
) *ParkingService {
	return &ParkingService{
		repo:        repo,
		cache:       cache,
		bookingRepo: bookingRepo,
		photos:      photos,
	}
}

func (s *ParkingService) ExploreList(ctx context.Context, f *dto.ExploreParkingFilter, limit uint64, offset uint64) ([]*dto.ExploreParking, error) {
	const op = "application.ParkingService.ExploreList"

	if f == nil {
		f = &dto.ExploreParkingFilter{}
	}

	start := time.Now()
	end := time.Now()
	if f.AvailableFrom != nil && f.AvailableTo != nil {
		start = *f.AvailableFrom
		end = *f.AvailableTo
	}

	bookedIDs, err := s.bookingRepo.GetBookedParkingIDsInRange(ctx, start, end)
	if err != nil {
		return nil, fmt.Errorf("%s: get booked parking ids: %w", op, errs.MapRepoError(err))
	}
	f.ExcludedParkingIDs = bookedIDs

	parkings, err := s.repo.ListExploreParking(ctx, f, limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	return parkings, nil
}

func (s *ParkingService) CreateListing(ctx context.Context, ownerID uuid.UUID, in dto.CreateListingInput) (*aggregate.Parking, error) {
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
		t, err = time.Parse("15:04", *in.Rules.OvernightRemovalTime)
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

func (s *ParkingService) GetSpot(ctx context.Context, parkingID uuid.UUID) (*dto.Parking, error) {
	p, err := s.cachedParking(ctx, parkingID)
	if err != nil {
		return nil, err
	}

	photos, err := s.photos.GetByParkingID(ctx, parkingID)
	if err != nil {
		return nil, fmt.Errorf("get parking photos: %w", errs.MapRepoError(err))
	}
	p.PhotoIDs = make([]uuid.UUID, 0, len(photos))
	for _, ph := range photos {
		p.PhotoIDs = append(p.PhotoIDs, ph.ID)
	}

	return p, nil
}

func (s *ParkingService) ListSpots(ctx context.Context, ownerID uuid.UUID, limit, offset uint64) ([]*dto.ExploreParking, error) {
	if offset == 0 {
		if cached, err := s.cache.GetParkingList(ctx, ownerID); err == nil {
			return cached, nil
		}
	}

	filter := &dto.ExploreParkingFilter{OwnerID: &ownerID, OwnerView: true}
	parkings, err := s.repo.ListExploreParking(ctx, filter, limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	if offset == 0 {
		_ = s.cache.SetParkingList(ctx, ownerID, parkings)
	}
	return parkings, nil
}

func (s *ParkingService) ListSpotsDetails(ctx context.Context, ownerID uuid.UUID, limit, offset uint64) ([]*dto.Parking, error) {
	parkings, err := s.repo.ListParking(ctx, ownerID, limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	for _, p := range parkings {
		photos, photoErr := s.photos.GetByParkingID(ctx, p.Parking.ID.UUID())
		if photoErr != nil {
			return nil, fmt.Errorf("get parking photos: %w", errs.MapRepoError(photoErr))
		}
		p.PhotoIDs = make([]uuid.UUID, 0, len(photos))
		for _, ph := range photos {
			p.PhotoIDs = append(p.PhotoIDs, ph.ID)
		}
	}

	return parkings, nil
}

func (s *ParkingService) CountParkings(ctx context.Context) (int64, error) {
	count, err := s.repo.CountParkings(ctx)
	if err != nil {
		return 0, errs.MapRepoError(err)
	}
	return count, nil
}

func (s *ParkingService) UpdateSpotDetails(ctx context.Context, ownerID, parkingID uuid.UUID, role string, in dto.UpdateDetailsInput) error {
	p, err := s.ownerParking(ctx, ownerID, parkingID, role)
	if err != nil {
		return err
	}

	if in.SpotType != nil {
		var spotType entity.SpotType
		spotType, err = entity.NewSpotTypeFromString(*in.SpotType)
		if err != nil {
			return errs.ErrInvalidSpotType("invalid spot type")
		}
		p.Parking.SpotType = spotType
	}

	if in.Description != nil {
		p.Parking.Description = in.Description
	}

	if in.Title != nil && len(*in.Title) > 0 {
		p.Parking.Title = *in.Title
	}

	if in.MaxVehicleSize != nil {
		var vehicleSize entity.VehicleSize
		vehicleSize, err = entity.NewVehicleSizeFromString(*in.MaxVehicleSize)
		if err != nil {
			return errs.ErrInvalidVehicleSize("invalid vehicle size name")
		}
		p.Parking.MaxVehicleSize = vehicleSize
	}

	p.Parking.UpdatedAt = time.Now()
	if err = s.repo.UpdateParking(ctx, p.Parking); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.InvalidateParking(ctx, parkingID, ownerID)

	return nil
}

func (s *ParkingService) UpdateLocation(ctx context.Context, ownerID, parkingID uuid.UUID, role string, in dto.LocationInput) error {
	p, err := s.ownerParking(ctx, ownerID, parkingID, role)
	if err != nil {
		return err
	}

	loc, err := entity.NewLocation(in.Address, in.Latitude, in.Longitude)
	if err != nil {
		return errs.ErrInvalidLocation("invalid location: " + err.Error())
	}

	p.Parking.Location = &loc
	p.Parking.UpdatedAt = time.Now()
	if err = s.repo.UpdateParking(ctx, p.Parking); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.InvalidateParking(ctx, parkingID, ownerID)

	return nil
}

func (s *ParkingService) UpdatePricing(ctx context.Context, ownerID, parkingID uuid.UUID, role string, in dto.UpdatePricingInput) error {
	p, err := s.ownerParking(ctx, ownerID, parkingID, role)
	if err != nil {
		return err
	}

	if in.HourlyRate != nil {
		if *in.HourlyRate <= 0 {
			return errs.ErrPriceNotPositive("hourly rate must be positive")
		}
		p.Parking.Rate.HourlyRate = utils.Float64Ptr(*in.HourlyRate)
	}
	if in.DailyRate != nil {
		if *in.DailyRate <= 0 {
			return errs.ErrPriceNotPositive("daily rate must be positive")
		}
		p.Parking.Rate.DailyRate = utils.Float64Ptr(*in.DailyRate)
	}
	if in.MinimumBookingDurationHours != nil {
		p.Parking.Rate.MinimumBookingDurationHours = *in.MinimumBookingDurationHours
	}

	p.Parking.UpdatedAt = time.Now()
	if err = s.repo.UpdateParking(ctx, p.Parking); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.InvalidateParking(ctx, parkingID, ownerID)

	return nil
}

func (s *ParkingService) UpdateRules(ctx context.Context, ownerID, parkingID uuid.UUID, role string, in dto.UpdateRulesInput) error {
	p, err := s.ownerParking(ctx, ownerID, parkingID, role)
	if err != nil {
		return err
	}

	requiresEntryCode := p.Parking.Rules.RequiresEntryCode
	entryCode := p.Parking.Rules.EntryCode
	noOvernightParking := p.Parking.Rules.NoOvernightParking
	overnightRemovalTime := p.Parking.Rules.OvernightRemovalTime
	requiresCallBeforeArrival := p.Parking.Rules.RequiresCallBeforeArrival
	callBeforeArrivalMinutes := p.Parking.Rules.CallBeforeArrivalMinutes
	entryInstructions := p.Parking.Rules.EntryInstructions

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
	if err != nil {
		return errs.ErrValidationFailed("invalid access rules: " + err.Error())
	}

	p.Parking.Rules = newRules
	p.Parking.UpdatedAt = time.Now()
	if err = s.repo.UpdateParking(ctx, p.Parking); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.InvalidateParking(ctx, parkingID, ownerID)

	return nil
}

func (s *ParkingService) DeleteParking(ctx context.Context, ownerID, parkingID uuid.UUID, role string) error {
	p, err := s.ownerParking(ctx, ownerID, parkingID, role)
	if err != nil {
		return err
	}

	if err = s.repo.DeleteParking(ctx, p.Parking.ID.UUID()); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.InvalidateParking(ctx, p.Parking.ID.UUID(), p.Parking.OwnerID.UUID())

	return nil
}

// cachedParking tries cache first, falls back to DB, populates cache on miss.
func (s *ParkingService) cachedParking(ctx context.Context, id uuid.UUID) (*dto.Parking, error) {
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

func (s *ParkingService) ownerParking(ctx context.Context, ownerID, parkingID uuid.UUID, role string) (*dto.Parking, error) {
	p, err := s.cachedParking(ctx, parkingID)
	if err != nil {
		return nil, err
	}

	if authErr := authorizeParkingOwner(p, ownerID, role); authErr != nil {
		return nil, authErr
	}

	return p, nil
}

// authorizeParkingOwner lets only the listing's owner or an admin change a parking listing.
func authorizeParkingOwner(p *dto.Parking, userID uuid.UUID, role string) error {
	if role != string(entity.AdminRole) && p.Parking.OwnerID.UUID() != userID {
		return errs.ErrNotOwner("user does not own this parking spot")
	}

	return nil
}
