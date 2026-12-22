package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/find-parking/internal/domain/entity"
)

// Listing is a listing as the index holds it, copied from parking-operation.
type Listing struct {
	ID             uuid.UUID
	Title          string
	Description    *string
	Location       entity.Location
	SpotType       entity.SpotType
	MaxVehicleSize entity.VehicleSize
	Rate           entity.ParkingRate
	// CoverPhotoID is nil while the listing has no photos.
	CoverPhotoID *uuid.UUID
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Rating is what all the reviews of a listing add up to. Average is 0 without reviews.
type Rating struct {
	Average float64
	Count   int
	Perks   entity.ParkingPerks
}
