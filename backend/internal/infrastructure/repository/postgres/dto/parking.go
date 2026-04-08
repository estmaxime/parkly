package dto

import (
	"database/sql"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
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
	EntryInstructions           sql.NullString  `db:"entry_instructions"`
	NoOvernightParking          bool            `db:"no_overnight_parking"`
	OvernightRemovalTime        sql.NullTime    `db:"overnight_removal_time"`
	RequiresCallBeforeArrival   bool            `db:"requires_call_before_arrival"`
	CallBeforeArrivalMinutes    sql.NullInt64   `db:"call_before_arrival_minutes"`
	RequiresEntryCode           bool            `db:"requires_entry_code"`
	EntryCode                   sql.NullString  `db:"entry_code"`
	PublishedAt                 sql.NullTime    `db:"published_at"`
	CreatedAt                   time.Time       `db:"created_at"`
	UpdatedAt                   time.Time       `db:"updated_at"`
}

func (p *ParkingDBDTO) Values() []any {
	return []any{
		p.ID, p.OwnerID, p.Title, p.Description, p.Address, p.Latitude, p.Longitude,
		p.SpotType, p.MaxVehicleSize, p.HourlyRate, p.DailyRate, p.MinimumBookingDurationHours,
		p.EntryInstructions, p.NoOvernightParking, p.OvernightRemovalTime,
		p.RequiresCallBeforeArrival, p.CallBeforeArrivalMinutes, p.RequiresEntryCode, p.EntryCode, p.PublishedAt,
		p.CreatedAt, p.UpdatedAt,
	}
}

func ParkingDBDTOFromEntity(p *aggregate.Parking) *ParkingDBDTO {
	d := &ParkingDBDTO{
		ID:                          p.ID.UUID(),
		OwnerID:                     p.OwnerID.UUID(),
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

	d.PublishedAt = timeToNullTime(p.PublishedAt)

	return d
}

func (d *ParkingDBDTO) ToEntity() *aggregate.Parking {
	var loc *entity.Location
	if d.Address.Valid || d.Latitude.Valid || d.Longitude.Valid {
		l := entity.Location{
			Address:   d.Address.String,
			Latitude:  d.Latitude.Float64,
			Longitude: d.Longitude.Float64,
		}
		loc = &l
	}

	rules := &entity.AccessRules{
		EntryInstructions:         nullStringToPtr(d.EntryInstructions),
		NoOvernightParking:        d.NoOvernightParking,
		OvernightRemovalTime:      nullTimeToTimePtr(d.OvernightRemovalTime),
		RequiresCallBeforeArrival: d.RequiresCallBeforeArrival,
		CallBeforeArrivalMinutes:  nullInt64ToIntPtr(d.CallBeforeArrivalMinutes),
		RequiresEntryCode:         d.RequiresEntryCode,
		EntryCode:                 nullStringToPtr(d.EntryCode),
	}

	return &aggregate.Parking{
		ID:             entity.ParkingID(d.ID),
		OwnerID:        entity.UserID(d.OwnerID),
		Title:          d.Title,
		Description:    nullStringToPtr(d.Description),
		Location:       loc,
		SpotType:       entity.SpotType(d.SpotType),
		MaxVehicleSize: entity.VehicleSize(d.MaxVehicleSize),
		Rate: entity.ParkingRate{
			HourlyRate:                  nullFloat64ToPtr(d.HourlyRate),
			DailyRate:                   nullFloat64ToPtr(d.DailyRate),
			MinimumBookingDurationHours: d.MinimumBookingDurationHours,
		},
		Rules:       rules,
		PublishedAt: nullTimeToTimePtr(d.PublishedAt),
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}
