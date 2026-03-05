package services

import (
	"context"
	"database/sql"
	"math"
	"sort"
	"strings"
	"time"

	"parkly-backend/internal/domain/entities"

	"github.com/google/uuid"

	errs "parkly-backend/internal/infrastructure/errs"
)

type ParkingRepository interface {
	Create(ctx context.Context, parking *entities.Parking) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Parking, error)
	List(ctx context.Context) ([]*entities.Parking, error)
	ListByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]*entities.Parking, error)
	Update(ctx context.Context, parking *entities.Parking) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type PhotoReadRepository interface {
	GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*entities.ParkingPhoto, error)
	CountByParkingID(ctx context.Context, parkingID uuid.UUID) (int, error)
}

type ReviewReadRepository interface {
	GetByParkingID(ctx context.Context, parkingID uuid.UUID) ([]*entities.Review, error)
}

type ExploreFilter struct {
	Query       string
	Lat         *float64
	Lng         *float64
	RadiusM     float64
	VehicleType string
	SpotType    string
	PriceMin    *float64
	PriceMax    *float64
	PricingMode string
	SortBy      string
}

type ExploreItem struct {
	ID             uuid.UUID
	Title          string
	AddressShort   string
	Lat            float64
	Lng            float64
	PriceFrom      float64
	PricingMode    string
	RatingAvg      float64
	RatingCount    int
	DistanceMeters float64
	CoverPhotoID   *uuid.UUID
}

type ParkingDetails struct {
	Parking     *entities.Parking
	Photos      []*entities.ParkingPhoto
	Reviews     []*entities.Review
	RatingAvg   float64
	RatingCount int
}

type CreateListingInput struct {
	Title          string
	Description    string
	SpotType       entities.SpotType
	MaxVehicleSize entities.VehicleSize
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

func (s *ParkingService) ExploreList(ctx context.Context, f ExploreFilter) ([]ExploreItem, error) {
	all, err := s.parkings.List(ctx)
	if err != nil {
		return nil, err
	}

	if f.PricingMode == "" {
		f.PricingMode = "hour"
	}

	var items []ExploreItem
	for _, p := range all {
		if !matchesFilters(p, f) {
			continue
		}

		var dist float64
		if f.Lat != nil && f.Lng != nil && p.Latitude.Valid && p.Longitude.Valid {
			dist = haversineMeters(*f.Lat, *f.Lng, p.Latitude.Float64, p.Longitude.Float64)
			if f.RadiusM > 0 && dist > f.RadiusM {
				continue
			}
		}

		avg, cnt := s.parkingRating(ctx, p.ID)
		coverID := s.coverPhotoID(ctx, p.ID)

		items = append(items, ExploreItem{
			ID:             p.ID,
			Title:          p.Title,
			AddressShort:   nullStr(p.Address),
			Lat:            nullFloat(p.Latitude),
			Lng:            nullFloat(p.Longitude),
			PriceFrom:      priceFrom(p, f.PricingMode),
			PricingMode:    f.PricingMode,
			RatingAvg:      avg,
			RatingCount:    cnt,
			DistanceMeters: dist,
			CoverPhotoID:   coverID,
		})
	}

	sortExploreItems(items, f)
	return items, nil
}

func (s *ParkingService) GetPublicDetails(ctx context.Context, id uuid.UUID) (*ParkingDetails, error) {
	p, err := s.parkings.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	photos, err := s.photos.GetByParkingID(ctx, p.ID)
	if err != nil {
		return nil, err
	}

	reviews, err := s.reviews.GetByParkingID(ctx, p.ID)
	if err != nil {
		return nil, err
	}

	avg, cnt := avgRating(reviews)
	return &ParkingDetails{
		Parking:     p,
		Photos:      photos,
		Reviews:     reviews,
		RatingAvg:   avg,
		RatingCount: cnt,
	}, nil
}

func (s *ParkingService) CreateListing(ctx context.Context, ownerID uuid.UUID, in CreateListingInput) (*entities.Parking, error) {
	now := time.Now()
	p := &entities.Parking{
		ID:             uuid.New(),
		OwnerID:        ownerID,
		Title:          in.Title,
		Description:    toNullString(in.Description),
		SpotType:       in.SpotType,
		MaxVehicleSize: in.MaxVehicleSize,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.parkings.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *ParkingService) ListMySpots(ctx context.Context, ownerID uuid.UUID) ([]*entities.Parking, error) {
	return s.parkings.ListByOwnerID(ctx, ownerID)
}

func (s *ParkingService) GetMySpot(ctx context.Context, ownerID, parkingID uuid.UUID) (*ParkingDetails, error) {
	p, err := s.ownerParking(ctx, ownerID, parkingID)
	if err != nil {
		return nil, err
	}

	photos, err := s.photos.GetByParkingID(ctx, p.ID)
	if err != nil {
		return nil, err
	}

	reviews, err := s.reviews.GetByParkingID(ctx, p.ID)
	if err != nil {
		return nil, err
	}

	avg, cnt := avgRating(reviews)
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
		p.Description = toNullString(*in.Description)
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

	p.Address = toNullString(in.Address)
	p.Latitude = sql.NullFloat64{Float64: in.Latitude, Valid: true}
	p.Longitude = sql.NullFloat64{Float64: in.Longitude, Valid: true}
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
			return errs.ErrPriceNotPositive
		}
		p.HourlyRate = sql.NullFloat64{Float64: *in.HourlyRate, Valid: true}
	}
	if in.DailyRate != nil {
		if *in.DailyRate <= 0 {
			return errs.ErrPriceNotPositive
		}
		p.DailyRate = sql.NullFloat64{Float64: *in.DailyRate, Valid: true}
	}
	if in.MinimumBookingDurationHours != nil {
		p.MinimumBookingDurationHours = *in.MinimumBookingDurationHours
	}

	p.UpdatedAt = time.Now()
	return s.parkings.Update(ctx, p)
}

func (s *ParkingService) UpdateRules(ctx context.Context, ownerID, parkingID uuid.UUID, in UpdateRulesInput) error {
	p, err := s.ownerParking(ctx, ownerID, parkingID)
	if err != nil {
		return err
	}

	if in.NoOvernightParking != nil {
		p.NoOvernightParking = *in.NoOvernightParking
	}
	if in.OvernightRemovalTime != nil {
		p.OvernightRemovalTime = toNullString(*in.OvernightRemovalTime)
	}
	if in.RequiresCallBeforeArrival != nil {
		p.RequiresCallBeforeArrival = *in.RequiresCallBeforeArrival
	}
	if in.CallBeforeArrivalMinutes != nil {
		p.CallBeforeArrivalMinutes = sql.NullInt64{Int64: *in.CallBeforeArrivalMinutes, Valid: true}
	}
	if in.EntryInstructions != nil {
		p.EntryInstructions = toNullString(*in.EntryInstructions)
	}
	if in.RequiresEntryCode != nil {
		p.RequiresEntryCode = *in.RequiresEntryCode
	}
	if in.EntryCode != nil {
		p.EntryCode = toNullString(*in.EntryCode)
	}

	if p.RequiresEntryCode && !p.EntryCode.Valid {
		return errs.ErrEntryCodeRequired
	}

	p.UpdatedAt = time.Now()
	return s.parkings.Update(ctx, p)
}

func (s *ParkingService) PublishListing(ctx context.Context, ownerID, parkingID uuid.UUID) error {
	p, err := s.ownerParking(ctx, ownerID, parkingID)
	if err != nil {
		return err
	}

	photoCount, err := s.photos.CountByParkingID(ctx, p.ID)
	if err != nil {
		return err
	}

	hasPricing := p.HourlyRate.Valid || p.DailyRate.Valid
	if p.Title == "" || !p.Latitude.Valid || !p.Longitude.Valid || photoCount == 0 || !hasPricing {
		return errs.ErrMissingRequiredFields
	}
	if p.RequiresEntryCode && !p.EntryCode.Valid {
		return errs.ErrEntryCodeRequired
	}

	p.UpdatedAt = time.Now()
	return s.parkings.Update(ctx, p)
}

func (s *ParkingService) ownerParking(ctx context.Context, ownerID, parkingID uuid.UUID) (*entities.Parking, error) {
	p, err := s.parkings.GetByID(ctx, parkingID)
	if err != nil {
		return nil, err
	}
	if p.OwnerID != ownerID {
		return nil, errs.ErrNotOwner
	}
	return p, nil
}

func (s *ParkingService) parkingRating(ctx context.Context, parkingID uuid.UUID) (float64, int) {
	reviews, err := s.reviews.GetByParkingID(ctx, parkingID)
	if err != nil {
		return 0, 0
	}
	return avgRating(reviews)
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

func matchesFilters(p *entities.Parking, f ExploreFilter) bool {
	if f.Query != "" {
		q := strings.ToLower(f.Query)
		titleMatch := strings.Contains(strings.ToLower(p.Title), q)
		addrMatch := p.Address.Valid && strings.Contains(strings.ToLower(p.Address.String), q)
		if !titleMatch && !addrMatch {
			return false
		}
	}

	if f.VehicleType != "" {
		if vehicleSizeRank(entities.VehicleSize(f.VehicleType)) > vehicleSizeRank(p.MaxVehicleSize) {
			return false
		}
	}

	if f.SpotType != "" && entities.SpotType(f.SpotType) != p.SpotType {
		return false
	}

	price := priceFrom(p, f.PricingMode)
	if f.PriceMin != nil && price < *f.PriceMin {
		return false
	}
	if f.PriceMax != nil && price > *f.PriceMax {
		return false
	}

	return true
}

func priceFrom(p *entities.Parking, mode string) float64 {
	if mode == "day" && p.DailyRate.Valid {
		return p.DailyRate.Float64
	}
	if p.HourlyRate.Valid {
		return p.HourlyRate.Float64
	}
	if p.DailyRate.Valid {
		return p.DailyRate.Float64
	}
	return 0
}

func sortExploreItems(items []ExploreItem, f ExploreFilter) {
	sort.Slice(items, func(i, j int) bool {
		switch f.SortBy {
		case "price":
			return items[i].PriceFrom < items[j].PriceFrom
		case "rating":
			return items[i].RatingAvg > items[j].RatingAvg
		case "distance":
			return items[i].DistanceMeters < items[j].DistanceMeters
		default:
			if f.Lat != nil && f.Lng != nil {
				return items[i].DistanceMeters < items[j].DistanceMeters
			}
			return items[i].RatingAvg > items[j].RatingAvg
		}
	})
}

func avgRating(reviews []*entities.Review) (float64, int) {
	if len(reviews) == 0 {
		return 0, 0
	}
	var sum float64
	for _, r := range reviews {
		sum += float64(r.Rating)
	}
	return sum / float64(len(reviews)), len(reviews)
}

func vehicleSizeRank(v entities.VehicleSize) int {
	switch v {
	case entities.VehicleSizeCompact:
		return 1
	case entities.VehicleSizeSUV:
		return 2
	case entities.VehicleSizeVan:
		return 3
	default:
		return 0
	}
}

func haversineMeters(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6_371_000
	dLat := degToRad(lat2 - lat1)
	dLng := degToRad(lng2 - lng1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(degToRad(lat1))*math.Cos(degToRad(lat2))*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	return R * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func degToRad(d float64) float64 { return d * math.Pi / 180 }

func nullStr(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

func nullFloat(nf sql.NullFloat64) float64 {
	if nf.Valid {
		return nf.Float64
	}
	return 0
}

func toNullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}
