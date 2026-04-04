package dto

import (
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
)

type ParkingDetails struct {
	Parking     *aggregate.Parking
	Photos      []*aggregate.ParkingPhoto
	Reviews     []*aggregate.Review
	RatingAvg   float64
	RatingCount int
}

type CreateListingInput struct {
	Title          string
	Description    *string
	SpotType       string
	MaxVehicleSize string
	Location       LocationInput
	Pricing        PricingInput
	Rules          RulesInput
	Images [][]byte
}

type UpdateDetailsInput struct {
	Title          *string
	Description    *string
	SpotType       *string
	MaxVehicleSize *string
}

type LocationInput struct {
	Address   string
	Latitude  float64
	Longitude float64
}

type PricingInput struct {
	HourlyRate                  *float64
	DailyRate                   *float64
	MinimumBookingDurationHours int
}

type UpdatePricingInput struct {
	HourlyRate                  *float64
	DailyRate                   *float64
	MinimumBookingDurationHours *int
}

type RulesInput struct {
	NoOvernightParking        bool
	OvernightRemovalTime      *string
	RequiresCallBeforeArrival bool
	CallBeforeArrivalMinutes  *int
	RequiresEntryCode         bool
	EntryCode                 *string
	EntryInstructions         *string
}

type UpdateRulesInput struct {
	NoOvernightParking        *bool
	OvernightRemovalTime      *string
	RequiresCallBeforeArrival *bool
	CallBeforeArrivalMinutes  *int
	RequiresEntryCode         *bool
	EntryCode                 *string
	EntryInstructions         *string
}
