package request

// CreateParking mirrors application CreateListingInput with transport validation tags.
type CreateParking struct {
	OwnerID        string                `json:"owner_id" validate:"required,uuid"`
	Title          string                `json:"title" validate:"required,min=1,max=120"`
	Description    *string               `json:"description,omitempty" validate:"omitempty,max=2000"`
	SpotType       string                `json:"spot_type" validate:"required,oneof=driveway garage street"`
	MaxVehicleSize string                `json:"max_vehicle_size" validate:"required,oneof=compact suv van"`
	Location       CreateParkingLocation `json:"location" validate:"required"`
	Pricing        CreateParkingPricing  `json:"pricing" validate:"required"`
	Rules          CreateParkingRules    `json:"rules"`
}

type CreateParkingLocation struct {
	Address   string  `json:"address" validate:"required,min=1,max=255"`
	Latitude  float64 `json:"latitude" validate:"required,gte=-90,lte=90"`
	Longitude float64 `json:"longitude" validate:"required,gte=-180,lte=180"`
}

type CreateParkingPricing struct {
	HourlyRate                  *float64 `json:"hourly_rate,omitempty" validate:"required_without=DailyRate,omitempty,gt=0"`
	DailyRate                   *float64 `json:"daily_rate,omitempty" validate:"required_without=HourlyRate,omitempty,gt=0"`
	MinimumBookingDurationHours int      `json:"minimum_booking_duration_hours" validate:"gte=0"`
}

type CreateParkingRules struct {
	NoOvernightParking        bool    `json:"no_overnight_parking"`
	OvernightRemovalTime      *string `json:"overnight_removal_time" validate:"omitempty"`
	RequiresCallBeforeArrival bool    `json:"requires_call_before_arrival"`
	CallBeforeArrivalMinutes  *int    `json:"call_before_arrival_minutes" validate:"omitempty,gte=0"`
	RequiresEntryCode         bool    `json:"requires_entry_code"`
	EntryCode                 *string `json:"entry_code" validate:"omitempty,min=1,max=64"`
	EntryInstructions         *string `json:"entry_instructions" validate:"omitempty,max=500"`
}

type ListOwnerParkings struct {
	OwnerID string `query:"owner_id" validate:"required,uuid"`
}

type GetOwnerParkingDetails struct {
	OwnerID string `query:"owner_id" validate:"required,uuid"`
}

type UpdateParkingDetails struct {
	OwnerID        string  `json:"owner_id" validate:"required,uuid"`
	Title          *string `json:"title" validate:"omitempty,min=1,max=120"`
	Description    *string `json:"description" validate:"omitempty,max=2000"`
	SpotType       *string `json:"spot_type" validate:"omitempty,oneof=driveway garage street"`
	MaxVehicleSize *string `json:"max_vehicle_size" validate:"omitempty,oneof=compact suv van"`
}

type UpdateParkingLocation struct {
	OwnerID   string  `json:"owner_id" validate:"required,uuid"`
	Address   string  `json:"address" validate:"required,min=1,max=255"`
	Latitude  float64 `json:"latitude" validate:"required,gte=-90,lte=90"`
	Longitude float64 `json:"longitude" validate:"required,gte=-180,lte=180"`
}

type UpdateParkingPricing struct {
	OwnerID                     string   `json:"owner_id" validate:"required,uuid"`
	HourlyRate                  *float64 `json:"hourly_rate" validate:"omitempty,gt=0"`
	DailyRate                   *float64 `json:"daily_rate" validate:"omitempty,gt=0"`
	MinimumBookingDurationHours *int     `json:"minimum_booking_duration_hours" validate:"omitempty,gt=0"`
}

type UpdateParkingRules struct {
	OwnerID                   string  `json:"owner_id" validate:"required,uuid"`
	NoOvernightParking        *bool   `json:"no_overnight_parking"`
	OvernightRemovalTime      *string `json:"overnight_removal_time" validate:"omitempty"`
	RequiresCallBeforeArrival *bool   `json:"requires_call_before_arrival"`
	CallBeforeArrivalMinutes  *int    `json:"call_before_arrival_minutes" validate:"omitempty,gte=0"`
	RequiresEntryCode         *bool   `json:"requires_entry_code"`
	EntryCode                 *string `json:"entry_code" validate:"omitempty,min=1,max=64"`
	EntryInstructions         *string `json:"entry_instructions" validate:"omitempty,max=500"`
}

type PublishParking struct {
	OwnerID string `json:"owner_id" validate:"required,uuid"`
}
