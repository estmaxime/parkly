package application

import (
	"context"
	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/utils"
	"strings"
	"time"

	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/google/uuid"
)

type ParkingRepository interface {
	CreateParking(ctx context.Context, parking *aggregates.Parking) error
	GetParkingByID(ctx context.Context, id uuid.UUID) (*aggregates.Parking, error)
	ListParkings(ctx context.Context) ([]*aggregates.Parking, error)
	ListParkingsByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]*aggregates.Parking, error)
	UpdateParking(ctx context.Context, parking *aggregates.Parking) error
	DeleteParking(ctx context.Context, id uuid.UUID) error
}

type PhotoReadRepository interface {
	GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregates.ParkingPhoto, error)
	CountByParkingID(ctx context.Context, parkingID uuid.UUID) (int, error)
}

type ReviewReadRepository interface {
	GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregates.Review, error)
}

type ParkingCache interface {
	GetParkingByID(ctx context.Context, id uuid.UUID) (*aggregates.Parking, error)
	SetParking(ctx context.Context, parking *aggregates.Parking) error
	GetParkingList(ctx context.Context, ownerID uuid.UUID) ([]*aggregates.Parking, error)
	SetParkingList(ctx context.Context, ownerID uuid.UUID, parkings []*aggregates.Parking) error
	DeleteParkingList(ctx context.Context, ownerID uuid.UUID) error
	GetExploreList(ctx context.Context) ([]*aggregates.Parking, error)
	SetExploreList(ctx context.Context, parkings []*aggregates.Parking, ttl time.Duration) error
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
	var all []*aggregates.Parking

	if s.cache != nil {
		if cached, err := s.cache.GetExploreList(ctx); err == nil {
			all = cached
		}
	}
	if all == nil {
		var err error
		all, err = s.parkings.ListParkings(ctx)
		if err != nil {
			return nil, err
		}
		if s.cache != nil {
			_ = s.cache.SetExploreList(ctx, all, exploreListTTL)
		}
	}

	if f.PricingMode == "" {
		f.PricingMode = "hour"
	}

	var items []dto.ExploreItem
	for _, p := range all {
		if !matchesFilters(p, f) {
			continue
		}

		if p.Location == nil {
			continue
		}

		var dist float64
		if f.Lat != nil && f.Lng != nil {
			dist = utils.HaversineMeters(*f.Lat, *f.Lng, p.Location.Latitude, p.Location.Longitude)
			if f.RadiusM > 0 && dist > f.RadiusM {
				continue
			}
		}

		avg, cnt := s.parkingRating(ctx, p.ID.UUID())
		coverID := s.coverPhotoID(ctx, p.ID.UUID())

		items = append(items, dto.ExploreItem{
			ID:             p.ID.UUID(),
			Title:          p.Title,
			AddressShort:   p.Location.Address,
			Lat:            p.Location.Latitude,
			Lng:            p.Location.Longitude,
			PriceFrom:      dto.PriceFrom(p, f.PricingMode),
			PricingMode:    f.PricingMode,
			RatingAvg:      avg,
			RatingCount:    cnt,
			DistanceMeters: dist,
			CoverPhotoID:   coverID,
		})
	}

	dto.SortExploreItems(items, f)
	return items, nil
}

func (s *parkingService) GetPublicDetails(ctx context.Context, id uuid.UUID) (*dto.ParkingDetails, error) {
	p, err := s.cachedParking(ctx, id)
	if err != nil {
		return nil, err
	}

	photos, err := s.photos.GetByParkingID(ctx, p.ID.UUID())
	if err != nil {
		return nil, err
	}

	reviews, err := s.reviews.GetByParkingID(ctx, p.ID.UUID())
	if err != nil {
		return nil, err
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

func (s *parkingService) CreateListing(ctx context.Context, ownerID uuid.UUID, in dto.CreateListingInput) (*aggregates.Parking, error) {
	now := time.Now()
	p := &aggregates.Parking{
		ID:             entities.NewParkingID(),
		OwnerID:        entities.UserID(ownerID),
		Title:          in.Title,
		Description:    utils.ToStringPtr(in.Description),
		SpotType:       in.SpotType,
		MaxVehicleSize: in.MaxVehicleSize,
		Rate: entities.ParkingRate{
			HourlyRate:                  in.HourlyRate,
			DailyRate:                   in.DailyRate,
			MinimumBookingDurationHours: 1,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.parkings.CreateParking(ctx, p); err != nil {
		return nil, err
	}
	if s.cache != nil {
		_ = s.cache.DeleteParkingList(ctx, ownerID)
		_ = s.cache.DeleteExploreList(ctx)
	}
	return p, nil
}

func (s *parkingService) ListMySpots(ctx context.Context, ownerID uuid.UUID) ([]*aggregates.Parking, error) {
	if s.cache != nil {
		if cached, err := s.cache.GetParkingList(ctx, ownerID); err == nil {
			return cached, nil
		}
	}
	parkings, err := s.parkings.ListParkingsByOwnerID(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	if s.cache != nil {
		_ = s.cache.SetParkingList(ctx, ownerID, parkings)
	}
	return parkings, nil
}

func (s *parkingService) GetMySpot(ctx context.Context, ownerID, parkingID uuid.UUID) (*dto.ParkingDetails, error) {
	p, err := s.ownerParking(ctx, ownerID, parkingID)
	if err != nil {
		return nil, err
	}

	photos, err := s.photos.GetByParkingID(ctx, p.ID.UUID())
	if err != nil {
		return nil, err
	}

	reviews, err := s.reviews.GetByParkingID(ctx, p.ID.UUID())
	if err != nil {
		return nil, err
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

	if in.Title != nil {
		p.Title = *in.Title
	}
	if in.Description != nil {
		p.Description = utils.ToStringPtr(*in.Description)
	}
	if in.SpotType != nil {
		p.SpotType = *in.SpotType
	}
	if in.MaxVehicleSize != nil {
		p.MaxVehicleSize = *in.MaxVehicleSize
	}

	p.UpdatedAt = time.Now()
	if err = s.parkings.UpdateParking(ctx, p); err != nil {
		return err
	}
	if s.cache != nil {
		_ = s.cache.InvalidateParking(ctx, parkingID, ownerID)
	}
	return nil
}

func (s *parkingService) UpdateLocation(ctx context.Context, ownerID, parkingID uuid.UUID, in dto.UpdateLocationInput) error {
	p, err := s.ownerParking(ctx, ownerID, parkingID)
	if err != nil {
		return err
	}

	p.Location = &entities.Location{
		Address:   in.Address,
		Latitude:  in.Latitude,
		Longitude: in.Longitude,
	}
	p.UpdatedAt = time.Now()
	if err = s.parkings.UpdateParking(ctx, p); err != nil {
		return err
	}
	if s.cache != nil {
		_ = s.cache.InvalidateParking(ctx, parkingID, ownerID)
	}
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
		return err
	}
	if s.cache != nil {
		_ = s.cache.InvalidateParking(ctx, parkingID, ownerID)
	}
	return nil
}

func (s *parkingService) UpdateRules(ctx context.Context, ownerID, parkingID uuid.UUID, in dto.UpdateRulesInput) error {
	p, err := s.ownerParking(ctx, ownerID, parkingID)
	if err != nil {
		return err
	}

	if p.Rules == nil {
		p.Rules = &entities.AccessRules{}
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
		v := int(*in.CallBeforeArrivalMinutes)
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
		return err
	}
	if s.cache != nil {
		_ = s.cache.InvalidateParking(ctx, parkingID, ownerID)
	}
	return nil
}

func (s *parkingService) DeleteParking(ctx context.Context, ownerID, parkingID uuid.UUID) error {
	p, err := s.ownerParking(ctx, ownerID, parkingID)
	if err != nil {
		return err
	}
	if err = s.parkings.DeleteParking(ctx, p.ID.UUID()); err != nil {
		return err
	}
	if s.cache != nil {
		_ = s.cache.InvalidateParking(ctx, p.ID.UUID(), ownerID)
	}
	return nil
}

func (s *parkingService) PublishListing(ctx context.Context, ownerID, parkingID uuid.UUID) error {
	p, err := s.ownerParking(ctx, ownerID, parkingID)
	if err != nil {
		return err
	}

	photoCount, err := s.photos.CountByParkingID(ctx, p.ID.UUID())
	if err != nil {
		return err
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
		return err
	}
	if s.cache != nil {
		_ = s.cache.InvalidateParking(ctx, parkingID, ownerID)
	}
	return nil
}

// cachedParking tries cache first, falls back to DB, populates cache on miss.
func (s *parkingService) cachedParking(ctx context.Context, id uuid.UUID) (*aggregates.Parking, error) {
	if s.cache != nil {
		if cached, err := s.cache.GetParkingByID(ctx, id); err == nil {
			return cached, nil
		}
	}
	p, err := s.parkings.GetParkingByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if s.cache != nil {
		_ = s.cache.SetParking(ctx, p)
	}
	return p, nil
}

func (s *parkingService) ownerParking(ctx context.Context, ownerID, parkingID uuid.UUID) (*aggregates.Parking, error) {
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

func matchesFilters(p *aggregates.Parking, f dto.ExploreFilter) bool {
	if f.Query != "" {
		q := strings.ToLower(f.Query)
		titleMatch := strings.Contains(strings.ToLower(p.Title), q)
		addrMatch := p.Location != nil && strings.Contains(strings.ToLower(p.Location.Address), q)
		if !titleMatch && !addrMatch {
			return false
		}
	}

	if f.VehicleType != "" {
		if dto.VehicleSizeRank(entities.VehicleSize(f.VehicleType)) > dto.VehicleSizeRank(p.MaxVehicleSize) {
			return false
		}
	}

	if f.SpotType != "" && entities.SpotType(f.SpotType) != p.SpotType {
		return false
	}

	price := dto.PriceFrom(p, f.PricingMode)
	if f.PriceMin != nil && price < *f.PriceMin {
		return false
	}
	if f.PriceMax != nil && price > *f.PriceMax {
		return false
	}

	return true
}
