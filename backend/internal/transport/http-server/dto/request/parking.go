package request

import (
	"github.com/PureTeamLead/parkly/internal/domain/entities"
)

type CreateParkingRequest struct {
	OwnerID        string               `json:"owner_id"         validate:"required,uuid" format:"uuid" example:"11111111-1111-1111-1111-111111111111"`
	Title          string               `json:"title"            validate:"required,min=1,max=120" example:"Cozy driveway near city center"`
	Description    string               `json:"description"      validate:"omitempty,max=2000" example:"Easy access, covered from rain, camera monitored."`
	SpotType       entities.SpotType    `json:"spot_type"        validate:"required,oneof=driveway garage street" example:"driveway"`
	MaxVehicleSize entities.VehicleSize `json:"max_vehicle_size" validate:"required,oneof=compact suv van" example:"suv"`
	HourlyRate     *float64             `json:"hourly_rate"      validate:"omitempty,gt=0" example:"3.5"`
	DailyRate      *float64             `json:"daily_rate"       validate:"omitempty,gt=0" example:"20"`
}

type UpdateParkingDetailsRequest struct {
	Title          *string `json:"title"            validate:"omitempty,min=1,max=120" example:"Updated parking title"`
	Description    *string `json:"description"      validate:"omitempty,max=2000" example:"Updated description with access details."`
	SpotType       *string `json:"spot_type"        validate:"omitempty,oneof=driveway garage street" example:"garage"`
	MaxVehicleSize *string `json:"max_vehicle_size" validate:"omitempty,oneof=compact suv van" example:"van"`
}

type UpdateParkingLocationRequest struct {
	Address   string  `json:"address"   validate:"required,min=1,max=255" example:"Main Street 12, Bratislava"`
	Latitude  float64 `json:"latitude"  validate:"gte=-90,lte=90" example:"48.1486"`
	Longitude float64 `json:"longitude" validate:"gte=-180,lte=180" example:"17.1077"`
}

type UpdateParkingPricingRequest struct {
	HourlyRate                  *float64 `json:"hourly_rate"                    validate:"omitempty,gt=0" example:"4"`
	DailyRate                   *float64 `json:"daily_rate"                     validate:"omitempty,gt=0" example:"22"`
	MinimumBookingDurationHours *int     `json:"minimum_booking_duration_hours" validate:"omitempty,gt=0" example:"2"`
}

type UpdateParkingRulesRequest struct {
	NoOvernightParking        *bool   `json:"no_overnight_parking" example:"false"`
	OvernightRemovalTime      *string `json:"overnight_removal_time"       validate:"omitempty,timeofday" example:"22:30"`
	RequiresCallBeforeArrival *bool   `json:"requires_call_before_arrival" example:"true"`
	CallBeforeArrivalMinutes  *int64  `json:"call_before_arrival_minutes"  validate:"omitempty,gte=0" example:"15"`
	RequiresEntryCode         *bool   `json:"requires_entry_code" example:"true"`
	EntryCode                 *string `json:"entry_code"                   validate:"omitempty,min=1,max=64" example:"A1B2C3"`
	EntryInstructions         *string `json:"entry_instructions"           validate:"omitempty,max=500" example:"Call me when you arrive and use side gate."`
}
