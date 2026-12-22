// Package dto holds a search query and its results as the service layer
// passes them between the handler and the repository.
package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/find-parking/internal/domain/entity"
)

// SortField is what search results are ordered by.
type SortField string

// The orders search supports.
const (
	SortByDistance  SortField = "distance"
	SortByPrice     SortField = "price"
	SortByRating    SortField = "rating"
	SortByCreatedAt SortField = "created_at"
)

// SearchQuery is one search: a point and a radius, the filters, the order and the page.
type SearchQuery struct {
	Latitude  float64
	Longitude float64
	RadiusM   int
	// Text is matched against the title, description and address. Nil means no text filter.
	Text *string
	// SpotTypes and VehicleSizes keep listings with one of these values. Empty means any.
	SpotTypes    []entity.SpotType
	VehicleSizes []entity.VehicleSize
	// MinHourlyPrice and MaxHourlyPrice bound the hourly rate, or the daily rate / 24
	// when a listing has no hourly rate. Nil means no bound.
	MinHourlyPrice *float64
	MaxHourlyPrice *float64
	// StartTime and EndTime are the window the driver wants to park in: both or neither.
	StartTime *time.Time
	EndTime   *time.Time
	SortBy    SortField
	Desc      bool
	Limit     int
	Offset    int
}

// ParkingSummary is one search result: what the explore list and map show for a listing.
type ParkingSummary struct {
	ID             uuid.UUID
	Title          string
	Location       entity.Location
	SpotType       entity.SpotType
	MaxVehicleSize entity.VehicleSize
	Rate           entity.ParkingRate
	// RatingAverage is nil while the listing has no reviews.
	RatingAverage *float64
	RatingCount   int
	Perks         entity.ParkingPerks
	TotalBookings int
	// CoverPhotoID is nil when the listing has no cover photo.
	CoverPhotoID *uuid.UUID
	// DistanceM is the distance from the search point, in whole meters.
	DistanceM int
}
