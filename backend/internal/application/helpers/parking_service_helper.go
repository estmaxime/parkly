package helpers

import (
	"math"
	"sort"

	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/google/uuid"
)

// TODO: resolve, needed at all?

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

func HaversineMeters(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6_371_000
	dLat := degToRad(lat2 - lat1)
	dLng := degToRad(lng2 - lng1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(degToRad(lat1))*math.Cos(degToRad(lat2))*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	return R * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func degToRad(d float64) float64 { return d * math.Pi / 180 }

func StringValue(value *string) string {
	if value != nil {
		return *value
	}
	return ""
}

func Float64Value(value *float64) float64 {
	if value != nil {
		return *value
	}
	return 0
}

func ToStringPtr(s string) *string {
	if s == "" {
		return nil
	}
	v := s
	return &v
}

func Float64Ptr(v float64) *float64 {
	return &v
}

func Int64Ptr(v int64) *int64 {
	return &v
}

func HasStringValue(value *string) bool {
	return value != nil && *value != ""
}
