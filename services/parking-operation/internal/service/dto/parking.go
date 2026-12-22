// Package dto holds the service layer's inputs and read models.
package dto

import (
	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
)

// Parking is a listing with what is read next to it: its stats and its photos.
type Parking struct {
	Parking  *aggregate.Parking
	Stats    *ParkingStats
	PhotoIDs []uuid.UUID
}

// CreateListingInput is a new listing.
type CreateListingInput struct {
	Title          string
	Description    *string
	SpotType       string
	MaxVehicleSize string
	Location       LocationInput
	Pricing        PricingInput
	Rules          RulesInput
}

// UpdateListingInput is a partial change to a listing; nil fields keep their value.
// Location is replaced whole, Pricing and Rules change field by field.
type UpdateListingInput struct {
	Title *string
	// Description replaces the description; an empty string clears it.
	Description    *string
	SpotType       *string
	MaxVehicleSize *string
	Location       *LocationInput
	Pricing        *UpdatePricingInput
	Rules          *UpdateRulesInput
}

// LocationInput is a listing's address and coordinates.
type LocationInput struct {
	Address   string
	Latitude  float64
	Longitude float64
}

// PricingInput is a new listing's pricing.
type PricingInput struct {
	HourlyRate                  *float64
	DailyRate                   *float64
	MinimumBookingDurationHours int
}

// UpdatePricingInput is a partial change to a listing's pricing.
type UpdatePricingInput struct {
	HourlyRate                  *float64
	DailyRate                   *float64
	MinimumBookingDurationHours *int
}

// RulesInput is a new listing's access rules. OvernightRemovalTime is HH:MM.
type RulesInput struct {
	NoOvernightParking        bool
	OvernightRemovalTime      *string
	RequiresCallBeforeArrival bool
	CallBeforeArrivalMinutes  *int
	RequiresEntryCode         bool
	EntryCode                 *string
	EntryInstructions         *string
}

// UpdateRulesInput is a partial change to a listing's access rules. An empty
// EntryInstructions clears them.
type UpdateRulesInput struct {
	NoOvernightParking        *bool
	OvernightRemovalTime      *string
	RequiresCallBeforeArrival *bool
	CallBeforeArrivalMinutes  *int
	RequiresEntryCode         *bool
	EntryCode                 *string
	EntryInstructions         *string
}
