package dto

import (
	"time"

	"github.com/google/uuid"
)

type ExploreParkingFilter struct {
	OwnerID     *uuid.UUID
	Query       *string
	Lat         float64
	Lng         float64
	RadiusM     *float64
	VehicleType *string
	SpotType    *string
	PriceMin    *float64
	PriceMax    *float64
	SortBy      string
	Desc        bool
	// OwnerView skips the cover-photo INNER JOIN so owners can see listings without photos.
	OwnerView bool

	// AvailableFrom/AvailableTo define the requested booking window.
	// When set, parkings with any overlapping active booking are excluded.
	AvailableFrom *time.Time
	AvailableTo   *time.Time

	// ExcludedParkingIDs are parking IDs that must be omitted from results
	// (populated by the service after querying the booking repo).
	ExcludedParkingIDs []uuid.UUID
}
