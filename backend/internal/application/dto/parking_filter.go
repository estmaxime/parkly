package dto

import (
	"sort"
	"strings"

	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/google/uuid"
)

type ParkingFilter struct{}

type ListingFilter struct {
	Query       string
	VehicleType string
	SpotType    string
	PriceMin    *float64
	PriceMax    *float64
	PricingMode string
	OwnerID     *uuid.UUID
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

func (f ExploreFilter) ToListingFilter() ListingFilter {
	mode := strings.TrimSpace(f.PricingMode)
	if mode == "" {
		mode = "hour"
	}
	return ListingFilter{
		Query:       strings.TrimSpace(f.Query),
		VehicleType: strings.TrimSpace(f.VehicleType),
		SpotType:    strings.TrimSpace(f.SpotType),
		PriceMin:    f.PriceMin,
		PriceMax:    f.PriceMax,
		PricingMode: mode,
	}
}

func PriceFrom(p *aggregates.Parking, mode string) float64 {
	if mode == "day" && p.Rate.DailyRate != nil {
		return *p.Rate.DailyRate
	}
	if p.Rate.HourlyRate != nil {
		return *p.Rate.HourlyRate
	}
	if p.Rate.DailyRate != nil {
		return *p.Rate.DailyRate
	}
	return 0
}

func SortExploreItems(items []ExploreItem, f ExploreFilter) {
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

func AvgRating(reviews []*aggregates.Review) (float64, int) {
	if len(reviews) == 0 {
		return 0, 0
	}
	var sum float64
	for _, r := range reviews {
		sum += float64(r.Rating)
	}
	return sum / float64(len(reviews)), len(reviews)
}

func VehicleSizeRank(v entities.VehicleSize) int {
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
