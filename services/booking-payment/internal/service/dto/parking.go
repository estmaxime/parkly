package dto

import "github.com/google/uuid"

// Parking is what this service reads about a listing from parking-operation.
type Parking struct {
	ID      uuid.UUID
	OwnerID uuid.UUID
	Title   string
	// Location is nil when the listing has none, which its database allows.
	Location *ParkingLocation
	Rate     ParkingRate
	// EntryCode is nil when the listing has none.
	EntryCode *string
}

// ParkingLocation is where a listing is.
type ParkingLocation struct {
	Address   string
	Latitude  float64
	Longitude float64
}

// ParkingRate is a listing's pricing. Rates are decimal amounts in the
// service's currency (parking-operation's listings carry no currency yet).
type ParkingRate struct {
	HourlyRate                  *float64
	DailyRate                   *float64
	MinimumBookingDurationHours int
}
