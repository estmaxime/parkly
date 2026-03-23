package dto

import (
	"database/sql"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/google/uuid"
)

type ParkingDBDTO struct {
	ID                          uuid.UUID       `db:"id"`
	OwnerID                     uuid.UUID       `db:"owner_id"`
	Title                       string          `db:"title"`
	Description                 sql.NullString  `db:"description"`
	Address                     sql.NullString  `db:"address"`
	Latitude                    sql.NullFloat64 `db:"latitude"`
	Longitude                   sql.NullFloat64 `db:"longitude"`
	SpotType                    string          `db:"spot_type"`
	MaxVehicleSize              string          `db:"max_vehicle_size"`
	HourlyRate                  sql.NullFloat64 `db:"hourly_rate"`
	DailyRate                   sql.NullFloat64 `db:"daily_rate"`
	MinimumBookingDurationHours int             `db:"minimum_booking_duration_hours"`
	Rating                      sql.NullFloat64 `db:"rating"`
	TotalBookings               int             `db:"total_bookings"`
	EntryInstructions           sql.NullString  `db:"entry_instructions"`
	NoOvernightParking          bool            `db:"no_overnight_parking"`
	OvernightRemovalTime        sql.NullTime    `db:"overnight_removal_time"`
	RequiresCallBeforeArrival   bool            `db:"requires_call_before_arrival"`
	CallBeforeArrivalMinutes    sql.NullInt64   `db:"call_before_arrival_minutes"`
	RequiresEntryCode           bool            `db:"requires_entry_code"`
	EntryCode                   sql.NullString  `db:"entry_code"`
	CreatedAt                   time.Time       `db:"created_at"`
	UpdatedAt                   time.Time       `db:"updated_at"`
}

func (p *ParkingDBDTO) Values() []any {
	return []any{
		p.ID, p.OwnerID, p.Title, p.Description, p.Address, p.Latitude, p.Longitude,
		p.SpotType, p.MaxVehicleSize, p.HourlyRate, p.DailyRate, p.MinimumBookingDurationHours,
		p.Rating, p.TotalBookings, p.EntryInstructions, p.NoOvernightParking, p.OvernightRemovalTime,
		p.RequiresCallBeforeArrival, p.CallBeforeArrivalMinutes, p.RequiresEntryCode, p.EntryCode,
		p.CreatedAt, p.UpdatedAt,
	}
}

func ParkingDBDTOFromEntity(p *aggregates.Parking) *ParkingDBDTO {
	d := &ParkingDBDTO{
		ID:                          uuid.UUID(p.ID),
		OwnerID:                     uuid.UUID(p.OwnerID),
		Title:                       p.Title,
		Description:                 stringPtrToNullString(p.Description),
		SpotType:                    string(p.SpotType),
		MaxVehicleSize:              string(p.MaxVehicleSize),
		HourlyRate:                  float64PtrToNullFloat64(p.Rate.HourlyRate),
		DailyRate:                   float64PtrToNullFloat64(p.Rate.DailyRate),
		MinimumBookingDurationHours: p.Rate.MinimumBookingDurationHours,
		CreatedAt:                   p.CreatedAt,
		UpdatedAt:                   p.UpdatedAt,
	}

	if p.Location != nil {
		d.Address = sql.NullString{String: p.Location.Address, Valid: p.Location.Address != ""}
		d.Latitude = sql.NullFloat64{Float64: p.Location.Latitude, Valid: true}
		d.Longitude = sql.NullFloat64{Float64: p.Location.Longitude, Valid: true}
	}

	if p.Rules != nil {
		d.EntryInstructions = stringPtrToNullString(p.Rules.EntryInstructions)
		d.NoOvernightParking = p.Rules.NoOvernightParking
		d.OvernightRemovalTime = timeToNullTime(p.Rules.OvernightRemovalTime)
		d.RequiresCallBeforeArrival = p.Rules.RequiresCallBeforeArrival
		d.CallBeforeArrivalMinutes = intPtrToNullInt64(p.Rules.CallBeforeArrivalMinutes)
		d.RequiresEntryCode = p.Rules.RequiresEntryCode
		d.EntryCode = stringPtrToNullString(p.Rules.EntryCode)
	}

	return d
}

func (d *ParkingDBDTO) ToEntity() *aggregates.Parking {
	var loc *entities.Location
	if d.Address.Valid || d.Latitude.Valid || d.Longitude.Valid {
		l := entities.Location{
			Address:   d.Address.String,
			Latitude:  d.Latitude.Float64,
			Longitude: d.Longitude.Float64,
		}
		loc = &l
	}

	rules := &entities.AccessRules{
		EntryInstructions:         nullStringToPtr(d.EntryInstructions),
		NoOvernightParking:        d.NoOvernightParking,
		OvernightRemovalTime:      nullTimeToTimePtr(d.OvernightRemovalTime),
		RequiresCallBeforeArrival: d.RequiresCallBeforeArrival,
		CallBeforeArrivalMinutes:  nullInt64ToIntPtr(d.CallBeforeArrivalMinutes),
		RequiresEntryCode:         d.RequiresEntryCode,
		EntryCode:                 nullStringToPtr(d.EntryCode),
	}

	return &aggregates.Parking{
		ID:             entities.ParkingID(d.ID),
		OwnerID:        entities.UserID(d.OwnerID),
		Title:          d.Title,
		Description:    nullStringToPtr(d.Description),
		Location:       loc,
		SpotType:       entities.SpotType(d.SpotType),
		MaxVehicleSize: entities.VehicleSize(d.MaxVehicleSize),
		Rate: entities.ParkingRate{
			HourlyRate:                  nullFloat64ToPtr(d.HourlyRate),
			DailyRate:                   nullFloat64ToPtr(d.DailyRate),
			MinimumBookingDurationHours: d.MinimumBookingDurationHours,
		},
		Rules:     rules,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
}
