package dto

import (
	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
)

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
