package request

import (
	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/google/uuid"
)

type CreateParking struct {
	Title       string  `json:"title" form:"title" validate:"required,min=1,max=120"`
	Description *string `json:"description" form:"description" validate:"omitempty,max=2000"`
	Address     string  `json:"address" form:"address" validate:"required,min=1,max=255"`
	Latitude    float64 `json:"latitude" form:"latitude" validate:"required,gte=-90,lte=90"`
	Longitude   float64 `json:"longitude" form:"longitude" validate:"required,gte=-180,lte=180"`

	SpotType       string `json:"spot_type" form:"spot_type" validate:"required,oneof=driveway garage street"`
	MaxVehicleSize string `json:"max_vehicle_size" form:"max_vehicle_size" validate:"required,oneof=compact suv van"`

	HourlyRate                  *float64 `json:"hourly_rate" form:"hourly_rate" validate:"omitempty,gt=0"`
	DailyRate                   *float64 `json:"daily_rate" form:"daily_rate" validate:"omitempty,gt=0"`
	MinimumBookingDurationHours int      `json:"minimum_booking_duration_hours" form:"minimum_booking_duration_hours" validate:"required,gt=0"`

	NoOvernightParking        bool    `json:"no_overnight_parking" form:"no_overnight_parking"`
	OvernightRemovalTime      *string `json:"overnight_removal_time" form:"overnight_removal_time" validate:"required_if=NoOvernightParking true,omitempty"`
	RequiresCallBeforeArrival bool    `json:"requires_call_before_arrival" form:"requires_call_before_arrival"`
	CallBeforeArrivalMinutes  *int    `json:"call_before_arrival_minutes" form:"call_before_arrival_minutes" validate:"required_if=RequiresCallBeforeArrival true,omitempty,gte=0"`
	RequiresEntryCode         bool    `json:"requires_entry_code" form:"requires_entry_code"`
	EntryCode                 *string `json:"entry_code" form:"entry_code" validate:"required_if=RequiresEntryCode true,omitempty,min=1,max=64"`
	EntryInstructions         *string `json:"entry_instructions" form:"entry_instructions" validate:"omitempty,max=500"`
}

type ExploreParkings struct {
	// Lat and Lng are required — pointer so lat=0/lng=0 (equator/prime meridian) are accepted.
	Lat *float64 `json:"latitude" query:"latitude" validate:"required,gte=-90,lte=90"`
	Lng *float64 `json:"longitude" query:"longitude" validate:"required,gte=-180,lte=180"`

	// OwnerID is an optional public filter — kept here because explore is a public endpoint.
	OwnerID     *string  `json:"owner_id" query:"owner_id" validate:"omitempty,uuid"`
	Query       *string  `json:"query" query:"query" validate:"omitempty,max=255"`
	RadiusM     *float64 `json:"radius_m" query:"radius_m" validate:"omitempty,gt=0"`
	VehicleType *string  `json:"vehicle_type" query:"vehicle_type" validate:"omitempty,oneof=compact suv van"`
	SpotType    *string  `json:"spot_type" query:"spot_type" validate:"omitempty,oneof=driveway garage street"`
	PriceMin    *float64 `json:"price_min" query:"price_min" validate:"omitempty,gt=0"`
	PriceMax    *float64 `json:"price_max" query:"price_max" validate:"omitempty,gt=0"`
	SortBy      *string  `json:"sort_by" query:"sort_by" validate:"omitempty,oneof=price rating distance created_at"`
	Limit       *uint64  `json:"limit" query:"limit" validate:"omitempty,gte=1"`
	Offset      *uint64  `json:"offset" query:"offset" validate:"omitempty,gte=0"`
}

type ListOwnerParkings struct {
	Limit  *uint64 `json:"limit" query:"limit" validate:"omitempty,gte=1"`
	Offset *uint64 `json:"offset" query:"offset" validate:"omitempty,gte=0"`
}

type UpdateParkingDetails struct {
	Title          *string `json:"title"           validate:"omitempty,min=1,max=120"`
	Description    *string `json:"description"     validate:"omitempty,max=2000"`
	SpotType       *string `json:"spot_type"       validate:"omitempty,oneof=driveway garage street"`
	MaxVehicleSize *string `json:"max_vehicle_size" validate:"omitempty,oneof=compact suv van"`
}

type UpdateParkingLocation struct {
	Address   string  `json:"address"   validate:"required,min=1,max=255"`
	Latitude  float64 `json:"latitude"  validate:"required,gte=-90,lte=90"`
	Longitude float64 `json:"longitude" validate:"required,gte=-180,lte=180"`
}

type UpdateParkingPricing struct {
	HourlyRate                  *float64 `json:"hourly_rate"                    validate:"omitempty,gt=0"`
	DailyRate                   *float64 `json:"daily_rate"                     validate:"omitempty,gt=0"`
	MinimumBookingDurationHours *int     `json:"minimum_booking_duration_hours" validate:"omitempty,gt=0"`
}

type UpdateParkingRules struct {
	NoOvernightParking        *bool   `json:"no_overnight_parking"`
	OvernightRemovalTime      *string `json:"overnight_removal_time"      validate:"omitempty"`
	RequiresCallBeforeArrival *bool   `json:"requires_call_before_arrival"`
	CallBeforeArrivalMinutes  *int    `json:"call_before_arrival_minutes" validate:"omitempty,gte=0"`
	RequiresEntryCode         *bool   `json:"requires_entry_code"`
	EntryCode                 *string `json:"entry_code"                  validate:"omitempty,min=1,max=64"`
	EntryInstructions         *string `json:"entry_instructions"          validate:"omitempty,max=500"`
}

func (ep ExploreParkings) ToApplicationFilter() (*dto.ExploreParkingFilter, uint64, uint64) {
	filter := &dto.ExploreParkingFilter{
		Lat:         *ep.Lat,
		Lng:         *ep.Lng,
		Query:       ep.Query,
		VehicleType: ep.VehicleType,
		SpotType:    ep.SpotType,
		PriceMin:    ep.PriceMin,
		PriceMax:    ep.PriceMax,
		RadiusM:     ep.RadiusM,
	}

	if ep.OwnerID != nil {
		if id, err := uuid.Parse(*ep.OwnerID); err == nil {
			filter.OwnerID = &id
		}
	}

	if ep.SortBy != nil {
		filter.SortBy = *ep.SortBy
	}

	var limit uint64 = 50
	if ep.Limit != nil {
		limit = *ep.Limit
	}
	var offset uint64
	if ep.Offset != nil {
		offset = *ep.Offset
	}

	return filter, limit, offset
}
