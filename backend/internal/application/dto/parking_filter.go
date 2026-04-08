package dto

import (
	"strings"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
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

type ExploreMode string

const (
	ExploreModeList ExploreMode = "list"
	ExploreModeMap  ExploreMode = "map"
)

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
	StartAt     *time.Time
	EndAt       *time.Time
}

type MapExploreFilter struct {
	Query       string
	VehicleType string
	SpotType    string
	PriceMin    *float64
	PriceMax    *float64
	PricingMode string
	StartAt     *time.Time
	EndAt       *time.Time
	SWLat       float64
	SWLng       float64
	NELat       float64
	NELng       float64
	Zoom        int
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

type MapRepresentation string

const (
	MapRepresentationSpot    MapRepresentation = "spot"
	MapRepresentationCluster MapRepresentation = "cluster"
)

type MapExploreMeta struct {
	Representation  MapRepresentation
	Zoom            int
	TotalCandidates int
}

type MapExploreItem struct {
	Type         string
	ID           *uuid.UUID
	Title        *string
	Lat          float64
	Lng          float64
	PriceFrom    *float64
	PricingMode  *string
	RatingAvg    *float64
	RatingCount  *int
	CoverPhotoID *uuid.UUID
	ClusterID    *string
	Count        *int
	PriceFromMin *float64
}

type MapSpotItem struct {
	ID           uuid.UUID
	Title        string
	Lat          float64
	Lng          float64
	PriceFrom    float64
	PricingMode  string
	RatingAvg    float64
	RatingCount  int
	CoverPhotoID *uuid.UUID
}

type MapClusterItem struct {
	ClusterID    string
	Lat          float64
	Lng          float64
	Count        int
	PriceFromMin float64
}

type MapExploreResponse struct {
	Meta  MapExploreMeta
	Items []MapExploreItem
}

func (f ExploreFilter) ToListingFilter() ListingFilter {
	mode := NormalizePricingMode(f.PricingMode)
	return ListingFilter{
		Query:       strings.TrimSpace(f.Query),
		VehicleType: strings.TrimSpace(f.VehicleType),
		SpotType:    strings.TrimSpace(f.SpotType),
		PriceMin:    f.PriceMin,
		PriceMax:    f.PriceMax,
		PricingMode: mode,
	}
}

func NormalizePricingMode(mode string) string {
	if strings.EqualFold(strings.TrimSpace(mode), "day") {
		return "day"
	}
	return "hour"
}

func AvgRating(reviews []*aggregate.Review) (float64, int) {
	if len(reviews) == 0 {
		return 0, 0
	}
	var sum float64
	for _, r := range reviews {
		sum += float64(r.Rating)
	}
	return sum / float64(len(reviews)), len(reviews)
}

func VehicleSizeRank(v entity.VehicleSize) int {
	switch v {
	case entity.VehicleSizeCompact:
		return 1
	case entity.VehicleSizeSUV:
		return 2
	case entity.VehicleSizeVan:
		return 3
	default:
		return 0
	}
}
