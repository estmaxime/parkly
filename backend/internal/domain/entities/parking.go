package entities

import (
	"time"

	"github.com/google/uuid"
)

// Parking represents a rentable parking spot listed by an owner.
type Parking struct {
	ID                          uuid.UUID
	OwnerID                     uuid.UUID
	Title                       string
	Description                 *string
	Address                     *string
	Latitude                    *float64
	Longitude                   *float64
	SpotType                    SpotType
	MaxVehicleSize              VehicleSize
	HourlyRate                  *float64
	DailyRate                   *float64
	MinimumBookingDurationHours int
	Rating                      *float64
	TotalBookings               int
	EntryInstructions           *string
	NoOvernightParking          bool
	OvernightRemovalTime        *string
	RequiresCallBeforeArrival   bool
	CallBeforeArrivalMinutes    *int64
	RequiresEntryCode           bool
	EntryCode                   *string
	CreatedAt                   time.Time
	UpdatedAt                   time.Time
}
