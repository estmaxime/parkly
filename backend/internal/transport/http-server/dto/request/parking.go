package request

import (
	"github.com/PureTeamLead/parkly/internal/domain/entities"
)

type CreateParkingRequest struct {
	OwnerID        string               `json:"owner_id"         validate:"required,uuid"`
	Title          string               `json:"title"            validate:"required,min=1,max=120"`
	Description    string               `json:"description"      validate:"omitempty,max=2000"`
	SpotType       entities.SpotType    `json:"spot_type"        validate:"required,oneof=driveway garage street"`
	MaxVehicleSize entities.VehicleSize `json:"max_vehicle_size" validate:"required,oneof=compact suv van"`
	HourlyRate     *float64             `json:"hourly_rate"      validate:"omitempty,gt=0"`
	DailyRate      *float64             `json:"daily_rate"        validate:"omitempty,gt=0"`
}

type UpdateParkingDetailsRequest struct {
	Title          *string `json:"title"            validate:"omitempty,min=1,max=120"`
	Description    *string `json:"description"      validate:"omitempty,max=2000"`
	SpotType       *string `json:"spot_type"        validate:"omitempty,oneof=driveway garage street"`
	MaxVehicleSize *string `json:"max_vehicle_size" validate:"omitempty,oneof=compact suv van"`
}

type UpdateParkingLocationRequest struct {
	Address   string  `json:"address"   validate:"required,min=1,max=255"`
	Latitude  float64 `json:"latitude"  validate:"gte=-90,lte=90"`
	Longitude float64 `json:"longitude" validate:"gte=-180,lte=180"`
}

type UpdateParkingPricingRequest struct {
	HourlyRate                  *float64 `json:"hourly_rate"                    validate:"omitempty,gt=0"`
	DailyRate                   *float64 `json:"daily_rate"                     validate:"omitempty,gt=0"`
	MinimumBookingDurationHours *int     `json:"minimum_booking_duration_hours" validate:"omitempty,gt=0"`
}

type UpdateParkingRulesRequest struct {
	NoOvernightParking        *bool   `json:"no_overnight_parking"`
	OvernightRemovalTime      *string `json:"overnight_removal_time"       validate:"omitempty,timeofday"`
	RequiresCallBeforeArrival *bool   `json:"requires_call_before_arrival"`
	CallBeforeArrivalMinutes  *int64  `json:"call_before_arrival_minutes"  validate:"omitempty,gte=0"`
	RequiresEntryCode         *bool   `json:"requires_entry_code"`
	EntryCode                 *string `json:"entry_code"                   validate:"omitempty,min=1,max=64"`
	EntryInstructions         *string `json:"entry_instructions"           validate:"omitempty,max=500"`
}
