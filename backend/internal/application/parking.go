package application

import (
	"context"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"

	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/google/uuid"
)

// TODO: parking photo is obligatory for listing

type ParkingRepository interface {
	CreateParking(ctx context.Context, parking *aggregate.Parking, photos []*aggregate.ParkingPhoto) error
	GetParkingByID(ctx context.Context, id uuid.UUID) (*aggregate.Parking, error)
	ListParkings(ctx context.Context, filter *dto.ListingFilter, limit, offset uint64) ([]*aggregate.Parking, error)
	UpdateParking(ctx context.Context, parking *aggregate.Parking) error
	DeleteParking(ctx context.Context, id uuid.UUID) error
}

type PhotoReadRepository interface {
	GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.ParkingPhoto, error)
	CountByParkingID(ctx context.Context, parkingID uuid.UUID) (int, error)
}

type ReviewReadRepository interface {
	GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregate.Review, error)
}

type ParkingCache interface {
	GetParkingByID(ctx context.Context, id uuid.UUID) (*aggregate.Parking, error)
	SetParking(ctx context.Context, parking *aggregate.Parking) error
	GetParkingList(ctx context.Context, ownerID uuid.UUID) ([]*aggregate.Parking, error)
	SetParkingList(ctx context.Context, ownerID uuid.UUID, parkings []*aggregate.Parking) error
	DeleteParkingList(ctx context.Context, ownerID uuid.UUID) error
	GetExploreList(ctx context.Context) ([]*aggregate.Parking, error)
	SetExploreList(ctx context.Context, parkings []*aggregate.Parking, ttl time.Duration) error
	DeleteExploreList(ctx context.Context) error
	InvalidateParking(ctx context.Context, id uuid.UUID, ownerID uuid.UUID) error
}

const exploreListTTL = 5 * time.Minute

type parkingService struct {
	parkings ParkingRepository
	photos   PhotoReadRepository
	reviews  ReviewReadRepository
	cache    ParkingCache
}

func NewParkingService(
	parkings ParkingRepository,
	photos PhotoReadRepository,
	reviews ReviewReadRepository,
	cache ParkingCache,
) *parkingService {
	return &parkingService{parkings: parkings, photos: photos, reviews: reviews, cache: cache}
}

func (s *parkingService) ExploreList(ctx context.Context, f dto.ExploreFilter) ([]dto.ExploreItem, error) {
	baseFilter := f.ToListingFilter()
	all, err := s.loadExploreSource(ctx, baseFilter)
	if err != nil {
		return nil, err
	}

	items := make([]dto.ExploreItem, 0, len(all))
	for _, p := range all {
		if p.Location == nil {
			continue
		}

		distance, withinRadius := distanceFromFilter(f, p)
		if !withinRadius {
			continue
		}

		avg, cnt := s.parkingRating(ctx, p.ID.UUID())
		coverID := s.coverPhotoID(ctx, p.ID.UUID())
		items = append(items, dto.ExploreItem{
			ID:             p.ID.UUID(),
			Title:          p.Title,
			AddressShort:   p.Location.Address,
			Lat:            p.Location.Latitude,
			Lng:            p.Location.Longitude,
			PriceFrom:      dto.PriceFrom(p, baseFilter.PricingMode),
			PricingMode:    baseFilter.PricingMode,
			RatingAvg:      avg,
			RatingCount:    cnt,
			DistanceMeters: distance,
			CoverPhotoID:   coverID,
		})
	}

	dto.SortExploreItems(items, f)
	return items, nil
}

func (s *parkingService) loadExploreSource(ctx context.Context, filter dto.ListingFilter) ([]*aggregate.Parking, error) {
	if canUseExploreCache(filter) {
		if cached, err := s.cache.GetExploreList(ctx); err == nil {
			return cached, nil
		}
	}

	all, err := s.parkings.ListParkings(ctx, &filter, 0, 0)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	if canUseExploreCache(filter) {
		_ = s.cache.SetExploreList(ctx, all, exploreListTTL)
	}
	return all, nil
}

func canUseExploreCache(filter dto.ListingFilter) bool {
	return filter.OwnerID == nil && filter.Query == "" && filter.VehicleType == "" && filter.SpotType == "" && filter.PriceMin == nil && filter.PriceMax == nil
}

func (s *parkingService) GetPublicDetails(ctx context.Context, id uuid.UUID) (*dto.ParkingDetails, error) {
	p, err := s.cachedParking(ctx, id)
	if err != nil {
		return nil, err
	}

	photos, err := s.photos.GetByParkingID(ctx, p.ID.UUID())
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	reviews, err := s.reviews.GetByParkingID(ctx, p.ID.UUID())
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	avg, cnt := dto.AvgRating(reviews)
	return &dto.ParkingDetails{
		Parking:     p,
		Photos:      photos,
		Reviews:     reviews,
		RatingAvg:   avg,
		RatingCount: cnt,
	}, nil
}

func (s *parkingService) CreateListing(ctx context.Context, ownerID uuid.UUID, in dto.CreateListingInput) (*aggregate.Parking, error) {
	if len(in.Images) < 1 {
		return nil, errs.ErrMissingRequiredFields("at least one photo is required when creating a parking listing")
	}
	if len(in.Images) > maxPhotosPerParking {
		return nil, errs.ErrMaxPhotosReached("cannot attach more than 5 photos when creating a parking listing")
	}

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

	photos := make([]*aggregate.ParkingPhoto, 0, len(in.Images))
	for i, img := range in.Images {
		photos = append(photos, &aggregate.ParkingPhoto{
			ID:        uuid.New(),
			ParkingID: p.ID,
			Image:     img,
			IsCover:   i == 0,
			SortOrder: i + 1,
		})
	}

	if err = s.parkings.CreateParking(ctx, p, photos); err != nil {
		return nil, errs.MapRepoError(err)
	}

	_ = s.cache.DeleteParkingList(ctx, ownerID)
	_ = s.cache.DeleteExploreList(ctx)

	return p, nil
}

func (s *parkingService) ListMySpots(ctx context.Context, ownerID uuid.UUID) ([]*aggregate.Parking, error) {
	if cached, err := s.cache.GetParkingList(ctx, ownerID); err == nil {
		return cached, nil
	}

	filter := dto.ListingFilter{OwnerID: &ownerID}
	parkings, err := s.parkings.ListParkings(ctx, &filter, 0, 0)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	_ = s.cache.SetParkingList(ctx, ownerID, parkings)
	return parkings, nil
}

func (s *parkingService) GetMySpot(ctx context.Context, ownerID, parkingID uuid.UUID) (*dto.ParkingDetails, error) {
	p, err := s.ownerParking(ctx, ownerID, parkingID)
	if err != nil {
		return nil, err
	}

	photos, err := s.photos.GetByParkingID(ctx, p.ID.UUID())
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	reviews, err := s.reviews.GetByParkingID(ctx, p.ID.UUID())
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	avg, cnt := dto.AvgRating(reviews)
	return &dto.ParkingDetails{
		Parking:     p,
		Photos:      photos,
		Reviews:     reviews,
		RatingAvg:   avg,
		RatingCount: cnt,
	}, nil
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

	if in.Title != nil {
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
	if err = s.parkings.UpdateParking(ctx, p); err != nil {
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

	p.Location = &entity.Location{
		Address:   in.Address,
		Latitude:  in.Latitude,
		Longitude: in.Longitude,
	}
	p.UpdatedAt = time.Now()
	if err = s.parkings.UpdateParking(ctx, p); err != nil {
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
	if err = s.parkings.UpdateParking(ctx, p); err != nil {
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

	if p.Rules == nil {
		p.Rules = &entity.AccessRules{}
	}

	if in.NoOvernightParking != nil {
		p.Rules.NoOvernightParking = *in.NoOvernightParking
	}

	if in.OvernightRemovalTime != nil {
		for _, layout := range []string{"15:04:05", "15:04"} {
			if t, parseErr := time.Parse(layout, *in.OvernightRemovalTime); parseErr == nil {
				p.Rules.OvernightRemovalTime = &t
				break
			}
		}
	}

	if in.RequiresCallBeforeArrival != nil {
		p.Rules.RequiresCallBeforeArrival = *in.RequiresCallBeforeArrival
	}
	if in.CallBeforeArrivalMinutes != nil {
		v := *in.CallBeforeArrivalMinutes
		p.Rules.CallBeforeArrivalMinutes = &v
	}
	if in.EntryInstructions != nil {
		p.Rules.EntryInstructions = utils.ToStringPtr(*in.EntryInstructions)
	}
	if in.RequiresEntryCode != nil {
		p.Rules.RequiresEntryCode = *in.RequiresEntryCode
	}
	if in.EntryCode != nil {
		p.Rules.EntryCode = utils.ToStringPtr(*in.EntryCode)
	}

	if p.Rules.RequiresEntryCode && !utils.HasStringValue(p.Rules.EntryCode) {
		return errs.ErrEntryCodeRequired("entry code is required when 'requires_entry_code' is true")
	}

	p.UpdatedAt = time.Now()
	if err = s.parkings.UpdateParking(ctx, p); err != nil {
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
	if err = s.parkings.DeleteParking(ctx, p.ID.UUID()); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.InvalidateParking(ctx, p.ID.UUID(), ownerID)

	return nil
}

func (s *parkingService) PublishListing(ctx context.Context, ownerID, parkingID uuid.UUID) error {
	p, err := s.ownerParking(ctx, ownerID, parkingID)
	if err != nil {
		return err
	}

	photoCount, err := s.photos.CountByParkingID(ctx, p.ID.UUID())
	if err != nil {
		return errs.MapRepoError(err)
	}

	hasPricing := p.Rate.HourlyRate != nil || p.Rate.DailyRate != nil
	if p.Title == "" || p.Location == nil || photoCount == 0 || !hasPricing {
		return errs.ErrMissingRequiredFields("title, location, photos, and pricing fields are missing")
	}
	if p.Rules != nil && p.Rules.RequiresEntryCode && !utils.HasStringValue(p.Rules.EntryCode) {
		return errs.ErrEntryCodeRequired("entry code is required when 'requires_entry_code' is true")
	}

	p.UpdatedAt = time.Now()
	if err = s.parkings.UpdateParking(ctx, p); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.InvalidateParking(ctx, parkingID, ownerID)
	return nil
}

// cachedParking tries cache first, falls back to DB, populates cache on miss.
func (s *parkingService) cachedParking(ctx context.Context, id uuid.UUID) (*aggregate.Parking, error) {
	if cached, err := s.cache.GetParkingByID(ctx, id); err == nil {
		return cached, nil
	}

	p, err := s.parkings.GetParkingByID(ctx, id)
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

func (s *parkingService) parkingRating(ctx context.Context, parkingID uuid.UUID) (float64, int) {
	reviews, err := s.reviews.GetByParkingID(ctx, parkingID)
	if err != nil {
		return 0, 0
	}
	return dto.AvgRating(reviews)
}

func (s *parkingService) coverPhotoID(ctx context.Context, parkingID uuid.UUID) *uuid.UUID {
	photos, err := s.photos.GetByParkingID(ctx, parkingID)
	if err != nil || len(photos) == 0 {
		return nil
	}
	for _, ph := range photos {
		if ph.IsCover {
			id := ph.ID
			return &id
		}
	}
	id := photos[0].ID
	return &id
}

func distanceFromFilter(f dto.ExploreFilter, p *aggregate.Parking) (float64, bool) {
	if f.Lat == nil || f.Lng == nil || p.Location == nil {
		return 0, true
	}

	distance := utils.HaversineMeters(*f.Lat, *f.Lng, p.Location.Latitude, p.Location.Longitude)
	if f.RadiusM > 0 && distance > f.RadiusM {
		return distance, false
	}
	return distance, true
}
