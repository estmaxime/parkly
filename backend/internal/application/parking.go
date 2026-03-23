package application

import (
	"context"
	"strings"
	"time"

	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/application/helpers"
	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/google/uuid"
)

type ParkingRepository interface {
	Create(ctx context.Context, parking *aggregates.Parking) error
	GetByID(ctx context.Context, id uuid.UUID) (*aggregates.Parking, error)
	List(ctx context.Context) ([]*aggregates.Parking, error)
	ListByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]*aggregates.Parking, error)
	Update(ctx context.Context, parking *aggregates.Parking) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type PhotoReadRepository interface {
	GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregates.ParkingPhoto, error)
	CountByParkingID(ctx context.Context, parkingID uuid.UUID) (int, error)
}

type ReviewReadRepository interface {
	GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*aggregates.Review, error)
}

type ParkingDetails struct {
	Parking     *aggregates.Parking
	Photos      []*aggregates.ParkingPhoto
	Reviews     []*aggregates.Review
	RatingAvg   float64
	RatingCount int
}

type CreateListingInput struct {
	Title          string
	Description    string
	SpotType       entities.SpotType
	MaxVehicleSize entities.VehicleSize
	HourlyRate     *float64
	DailyRate      *float64
}

type UpdateDetailsInput struct {
	Title          *string
	Description    *string
	SpotType       *entities.SpotType
	MaxVehicleSize *entities.VehicleSize
}

type UpdateLocationInput struct {
	Address   string
	Latitude  float64
	Longitude float64
}

type UpdatePricingInput struct {
	HourlyRate                  *float64
	DailyRate                   *float64
	MinimumBookingDurationHours *int
}

type UpdateRulesInput struct {
	NoOvernightParking        *bool
	OvernightRemovalTime      *string
	RequiresCallBeforeArrival *bool
	CallBeforeArrivalMinutes  *int64
	RequiresEntryCode         *bool
	EntryCode                 *string
	EntryInstructions         *string
}

type ParkingService struct {
	parkings ParkingRepository
	photos   PhotoReadRepository
	reviews  ReviewReadRepository
}

func NewParkingService(
	parkings ParkingRepository,
	photos PhotoReadRepository,
	reviews ReviewReadRepository,
) *ParkingService {
	return &ParkingService{parkings: parkings, photos: photos, reviews: reviews}
}

func (s *ParkingService) ExploreList(ctx context.Context, f helpers.ExploreFilter) ([]helpers.ExploreItem, error) {
	all, err := s.parkings.List(ctx)
	if err != nil {
		return nil, err
	}

	if f.PricingMode == "" {
		f.PricingMode = "hour"
	}

	var items []helpers.ExploreItem
	for _, p := range all {
		if !matchesFilters(p, f) {
			continue
		}

		if p.Location == nil {
			continue
		}

		var dist float64
		if f.Lat != nil && f.Lng != nil {
			dist = helpers.HaversineMeters(*f.Lat, *f.Lng, p.Location.Latitude, p.Location.Longitude)
			if f.RadiusM > 0 && dist > f.RadiusM {
				continue
			}
		}

		avg, cnt := s.parkingRating(ctx, uuid.UUID(p.ID))
		coverID := s.coverPhotoID(ctx, uuid.UUID(p.ID))

		items = append(items, helpers.ExploreItem{
			ID:             uuid.UUID(p.ID),
			Title:          p.Title,
			AddressShort:   p.Location.Address,
			Lat:            p.Location.Latitude,
			Lng:            p.Location.Longitude,
			PriceFrom:      helpers.PriceFrom(p, f.PricingMode),
			PricingMode:    f.PricingMode,
			RatingAvg:      avg,
			RatingCount:    cnt,
			DistanceMeters: dist,
			CoverPhotoID:   coverID,
		})
	}

	helpers.SortExploreItems(items, f)
	return items, nil
}

func (s *ParkingService) GetPublicDetails(ctx context.Context, id uuid.UUID) (*ParkingDetails, error) {
	p, err := s.parkings.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	photos, err := s.photos.GetByParkingID(ctx, uuid.UUID(p.ID))
	if err != nil {
		return nil, err
	}

	reviews, err := s.reviews.GetByParkingID(ctx, uuid.UUID(p.ID))
	if err != nil {
		return nil, err
	}

	avg, cnt := helpers.AvgRating(reviews)
	return &ParkingDetails{
		Parking:     p,
		Photos:      photos,
		Reviews:     reviews,
		RatingAvg:   avg,
		RatingCount: cnt,
	}, nil
}

func (s *ParkingService) CreateListing(ctx context.Context, ownerID uuid.UUID, in CreateListingInput) (*aggregates.Parking, error) {
	now := time.Now()
	p := &aggregates.Parking{
		ID:             entities.NewParkingID(),
		OwnerID:        entities.UserID(ownerID),
		Title:          in.Title,
		Description:    helpers.ToStringPtr(in.Description),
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

	if err := s.parkings.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *ParkingService) ListMySpots(ctx context.Context, ownerID uuid.UUID) ([]*aggregates.Parking, error) {
	return s.parkings.ListByOwnerID(ctx, ownerID)
}

func (s *ParkingService) GetMySpot(ctx context.Context, ownerID, parkingID uuid.UUID) (*ParkingDetails, error) {
	p, err := s.ownerParking(ctx, ownerID, parkingID)
	if err != nil {
		return nil, err
	}

	photos, err := s.photos.GetByParkingID(ctx, uuid.UUID(p.ID))
	if err != nil {
		return nil, err
	}

	reviews, err := s.reviews.GetByParkingID(ctx, uuid.UUID(p.ID))
	if err != nil {
		return nil, err
	}

	avg, cnt := helpers.AvgRating(reviews)
	return &ParkingDetails{
		Parking:     p,
		Photos:      photos,
		Reviews:     reviews,
		RatingAvg:   avg,
		RatingCount: cnt,
	}, nil
}

func (s *ParkingService) UpdateSpotDetails(ctx context.Context, ownerID, parkingID uuid.UUID, in UpdateDetailsInput) error {
	p, err := s.ownerParking(ctx, ownerID, parkingID)
	if err != nil {
		return err
	}

	if in.Title != nil {
		p.Title = *in.Title
	}
	if in.Description != nil {
		p.Description = helpers.ToStringPtr(*in.Description)
	}
	if in.SpotType != nil {
		p.SpotType = *in.SpotType
	}
	if in.MaxVehicleSize != nil {
		p.MaxVehicleSize = *in.MaxVehicleSize
	}

	p.UpdatedAt = time.Now()
	return s.parkings.Update(ctx, p)
}

func (s *ParkingService) UpdateLocation(ctx context.Context, ownerID, parkingID uuid.UUID, in UpdateLocationInput) error {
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
	return s.parkings.Update(ctx, p)
}

func (s *ParkingService) UpdatePricing(ctx context.Context, ownerID, parkingID uuid.UUID, in UpdatePricingInput) error {
	p, err := s.ownerParking(ctx, ownerID, parkingID)
	if err != nil {
		return err
	}

	if in.HourlyRate != nil {
		if *in.HourlyRate <= 0 {
			return errs.ErrPriceNotPositive("hourly rate must be positive")
		}
		p.Rate.HourlyRate = helpers.Float64Ptr(*in.HourlyRate)
	}
	if in.DailyRate != nil {
		if *in.DailyRate <= 0 {
			return errs.ErrPriceNotPositive("daily rate must be positive")
		}
		p.Rate.DailyRate = helpers.Float64Ptr(*in.DailyRate)
	}
	if in.MinimumBookingDurationHours != nil {
		p.Rate.MinimumBookingDurationHours = *in.MinimumBookingDurationHours
	}

	p.UpdatedAt = time.Now()
	return s.parkings.Update(ctx, p)
}

func (s *ParkingService) UpdateRules(ctx context.Context, ownerID, parkingID uuid.UUID, in UpdateRulesInput) error {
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
		p.Rules.EntryInstructions = helpers.ToStringPtr(*in.EntryInstructions)
	}
	if in.RequiresEntryCode != nil {
		p.Rules.RequiresEntryCode = *in.RequiresEntryCode
	}
	if in.EntryCode != nil {
		p.Rules.EntryCode = helpers.ToStringPtr(*in.EntryCode)
	}

	if p.Rules.RequiresEntryCode && !helpers.HasStringValue(p.Rules.EntryCode) {
		return errs.ErrEntryCodeRequired("entry code is required when 'requires_entry_code' is true")
	}

	p.UpdatedAt = time.Now()
	return s.parkings.Update(ctx, p)
}

func (s *ParkingService) PublishListing(ctx context.Context, ownerID, parkingID uuid.UUID) error {
	p, err := s.ownerParking(ctx, ownerID, parkingID)
	if err != nil {
		return err
	}

	photoCount, err := s.photos.CountByParkingID(ctx, uuid.UUID(p.ID))
	if err != nil {
		return err
	}

	hasPricing := p.Rate.HourlyRate != nil || p.Rate.DailyRate != nil
	if p.Title == "" || p.Location == nil || photoCount == 0 || !hasPricing {
		return errs.ErrMissingRequiredFields("title, location, photos, and pricing fields are missing")
	}
	if p.Rules != nil && p.Rules.RequiresEntryCode && !helpers.HasStringValue(p.Rules.EntryCode) {
		return errs.ErrEntryCodeRequired("entry code is required when 'requires_entry_code' is true")
	}

	p.UpdatedAt = time.Now()
	return s.parkings.Update(ctx, p)
}

func (s *ParkingService) ownerParking(ctx context.Context, ownerID, parkingID uuid.UUID) (*aggregates.Parking, error) {
	p, err := s.parkings.GetByID(ctx, parkingID)
	if err != nil {
		return nil, err
	}
	if uuid.UUID(p.OwnerID) != ownerID {
		return nil, errs.ErrNotOwner("user does not own this parking spot")
	}
	return p, nil
}

func (s *ParkingService) parkingRating(ctx context.Context, parkingID uuid.UUID) (float64, int) {
	reviews, err := s.reviews.GetByParkingID(ctx, parkingID)
	if err != nil {
		return 0, 0
	}
	return helpers.AvgRating(reviews)
}

func (s *ParkingService) coverPhotoID(ctx context.Context, parkingID uuid.UUID) *uuid.UUID {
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

func matchesFilters(p *aggregates.Parking, f helpers.ExploreFilter) bool {
	if f.Query != "" {
		q := strings.ToLower(f.Query)
		titleMatch := strings.Contains(strings.ToLower(p.Title), q)
		addrMatch := p.Location != nil && strings.Contains(strings.ToLower(p.Location.Address), q)
		if !titleMatch && !addrMatch {
			return false
		}
	}

	if f.VehicleType != "" {
		if helpers.VehicleSizeRank(entities.VehicleSize(f.VehicleType)) > helpers.VehicleSizeRank(p.MaxVehicleSize) {
			return false
		}
	}

	if f.SpotType != "" && entities.SpotType(f.SpotType) != p.SpotType {
		return false
	}

	price := helpers.PriceFrom(p, f.PricingMode)
	if f.PriceMin != nil && price < *f.PriceMin {
		return false
	}
	if f.PriceMax != nil && price > *f.PriceMax {
		return false
	}

	return true
}
