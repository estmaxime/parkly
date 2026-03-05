package request

import (
	"parkly-backend/internal/domain/entities"
)

type CreateParkingRequest struct {
	OwnerID        string               `json:"owner_id"`
	Title          string               `json:"title"`
	Description    string               `json:"description"`
	SpotType       entities.SpotType    `json:"spot_type"`
	MaxVehicleSize entities.VehicleSize `json:"max_vehicle_size"`
}

type UpdateParkingDetailsRequest struct {
	Title          *string `json:"title"`
	Description    *string `json:"description"`
	SpotType       *string `json:"spot_type"`
	MaxVehicleSize *string `json:"max_vehicle_size"`
}

type UpdateParkingLocationRequest struct {
	Address   string  `json:"address"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type UpdateParkingPricingRequest struct {
	HourlyRate                  *float64 `json:"hourly_rate"`
	DailyRate                   *float64 `json:"daily_rate"`
	MinimumBookingDurationHours *int     `json:"minimum_booking_duration_hours"`
}

type UpdateParkingRulesRequest struct {
	NoOvernightParking        *bool   `json:"no_overnight_parking"`
	OvernightRemovalTime      *string `json:"overnight_removal_time"`
	RequiresCallBeforeArrival *bool   `json:"requires_call_before_arrival"`
	CallBeforeArrivalMinutes  *int64  `json:"call_before_arrival_minutes"`
	RequiresEntryCode         *bool   `json:"requires_entry_code"`
	EntryCode                 *string `json:"entry_code"`
	EntryInstructions         *string `json:"entry_instructions"`
}
