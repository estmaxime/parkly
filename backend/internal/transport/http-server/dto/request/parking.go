package request

import (
	"fmt"
	"time"

	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/google/uuid"
)

type CreateParking struct {
	Title       string  `json:"title"       validate:"required,min=1,max=120"`
	Description *string `json:"description" validate:"omitempty,max=2000"`
	Address     string  `json:"address"     validate:"required,min=1,max=255"`
	Latitude    float64 `json:"latitude"    validate:"required,gte=-90,lte=90"`
	Longitude   float64 `json:"longitude"   validate:"required,gte=-180,lte=180"`

	SpotType       string `json:"spot_type"        validate:"required,oneof=driveway garage street electric_vehicle"`
	MaxVehicleSize string `json:"max_vehicle_size" validate:"required,oneof=compact suv van"`

	HourlyRate                  *float64 `json:"hourly_rate"                    validate:"required_without=DailyRate,omitempty,gt=0"`
	DailyRate                   *float64 `json:"daily_rate"                     validate:"required_without=HourlyRate,omitempty,gt=0"`
	MinimumBookingDurationHours int      `json:"minimum_booking_duration_hours" validate:"required,gt=0"`

	NoOvernightParking        bool    `json:"no_overnight_parking"`
	OvernightRemovalTime      *string `json:"overnight_removal_time"       validate:"required_if=NoOvernightParking true,omitempty"`
	RequiresCallBeforeArrival bool    `json:"requires_call_before_arrival"`
	CallBeforeArrivalMinutes  *int    `json:"call_before_arrival_minutes"  validate:"required_if=RequiresCallBeforeArrival true,omitempty,gte=0"`
	RequiresEntryCode         bool    `json:"requires_entry_code"`
	EntryCode                 *string `json:"entry_code"                   validate:"required_if=RequiresEntryCode true,omitempty,min=1,max=64"`
	EntryInstructions         *string `json:"entry_instructions"           validate:"omitempty,max=500"`
}

type GetSpot struct {
	ID string `param:"id" validate:"required,uuid"`
}

type GetParking struct {
	ParkingID string `param:"parking_id" validate:"required,uuid"`
}

type ExploreParkings struct {
	// Lat and Lng are required — pointer so lat=0/lng=0 (equator/prime meridian) are accepted.
	Lat *float64 `query:"latitude"  validate:"required,gte=-90,lte=90"`
	Lng *float64 `query:"longitude" validate:"required,gte=-180,lte=180"`

	// OwnerID is an optional public filter — kept here because explore is a public endpoint.
	OwnerID     *string  `query:"owner_id"     validate:"omitempty,uuid"`
	Query       *string  `query:"query"        validate:"omitempty,max=255"`
	RadiusM     *float64 `query:"radius_m"     validate:"omitempty,gt=0"`
	VehicleType *string  `query:"vehicle_type" validate:"omitempty,oneof=compact suv van"`
	SpotType    *string  `query:"spot_type"    validate:"omitempty,oneof=driveway garage street electric_vehicle"`
	PriceMin    *float64 `query:"price_min"    validate:"omitempty,gt=0"`
	PriceMax    *float64 `query:"price_max"    validate:"omitempty,gt=0"`
	SortBy      *string  `query:"sort_by"      validate:"omitempty,oneof=price rating distance created_at"`
	Desc        *bool    `query:"desc"         validate:"omitempty"`
	Limit       *uint64  `query:"limit"        validate:"omitempty,gte=1"`
	Offset      *uint64  `query:"offset"       validate:"omitempty,gte=0"`

	// StartTime and EndTime define the desired booking window (RFC3339).
	// When both are provided only parkings with no conflicting bookings are returned.
	// When omitted, parkings currently occupied are excluded (point-in-time = now).
	StartTime *string `query:"start_time" validate:"omitempty"`
	EndTime   *string `query:"end_time"   validate:"omitempty"`
}

type ListOwnerParkings struct {
	Limit  *uint64 `query:"limit"  validate:"omitempty,gte=1"`
	Offset *uint64 `query:"offset" validate:"omitempty,gte=0"`
}

type UpdateParkingDetails struct {
	ParkingID      string  `param:"parking_id"      validate:"required,uuid"`
	Title          *string `json:"title"            validate:"omitempty,min=1,max=120"`
	Description    *string `json:"description"      validate:"omitempty,max=2000"`
	SpotType       *string `json:"spot_type"        validate:"omitempty,oneof=driveway garage street electric_vehicle"`
	MaxVehicleSize *string `json:"max_vehicle_size" validate:"omitempty,oneof=compact suv van"`
}

type UpdateParkingLocation struct {
	ParkingID string  `param:"parking_id" validate:"required,uuid"`
	Address   string  `json:"address"     validate:"required,min=1,max=255"`
	Latitude  float64 `json:"latitude"    validate:"required,gte=-90,lte=90"`
	Longitude float64 `json:"longitude"   validate:"required,gte=-180,lte=180"`
}

type UpdateParkingPricing struct {
	ParkingID                   string   `param:"parking_id"                    validate:"required,uuid"`
	HourlyRate                  *float64 `json:"hourly_rate"                    validate:"omitempty,gt=0"`
	DailyRate                   *float64 `json:"daily_rate"                     validate:"omitempty,gt=0"`
	MinimumBookingDurationHours *int     `json:"minimum_booking_duration_hours" validate:"omitempty,gt=0"`
}

type UpdateParkingRules struct {
	ParkingID                 string  `param:"parking_id"                validate:"required,uuid"`
	NoOvernightParking        *bool   `json:"no_overnight_parking"`
	OvernightRemovalTime      *string `json:"overnight_removal_time"     validate:"omitempty"`
	RequiresCallBeforeArrival *bool   `json:"requires_call_before_arrival"`
	CallBeforeArrivalMinutes  *int    `json:"call_before_arrival_minutes" validate:"omitempty,gte=0"`
	RequiresEntryCode         *bool   `json:"requires_entry_code"`
	EntryCode                 *string `json:"entry_code"                 validate:"omitempty,min=1,max=64"`
	EntryInstructions         *string `json:"entry_instructions"         validate:"omitempty,max=500"`
}

type DeleteParking struct {
	ParkingID string `param:"parking_id" validate:"required,uuid"`
}

type AdminDeleteParking struct {
	ID string `param:"id" validate:"required,uuid"`
}

func (ep ExploreParkings) ToApplicationFilter() (*dto.ExploreParkingFilter, uint64, uint64, error) {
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

	if ep.Desc != nil {
		filter.Desc = *ep.Desc
	}

	if ep.StartTime != nil && ep.EndTime != nil {
		start, err := time.Parse(time.RFC3339, *ep.StartTime)
		if err != nil {
			return nil, 0, 0, err
		}
		end, err := time.Parse(time.RFC3339, *ep.EndTime)
		if err != nil {
			return nil, 0, 0, err
		}
		if !end.After(start) {
			return nil, 0, 0, errEndBeforeStart
		}
		filter.AvailableFrom = &start
		filter.AvailableTo = &end
	}

	var limit uint64 = 50
	if ep.Limit != nil {
		limit = *ep.Limit
	}
	var offset uint64
	if ep.Offset != nil {
		offset = *ep.Offset
	}

	return filter, limit, offset, nil
}

var errEndBeforeStart = fmt.Errorf("end_time must be after start_time")
