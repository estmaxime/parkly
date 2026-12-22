// Package dto holds the rows the Postgres repositories read and write, and
// their conversions to domain and service types.
package dto

import (
	"database/sql"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	appdto "github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
)

// Parking is a row of parkings, plus the stats read next to it.
type Parking struct {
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
	OvernightRemovalTime        *time.Time      `db:"overnight_removal_time"`
	RequiresCallBeforeArrival   bool            `db:"requires_call_before_arrival"`
	CallBeforeArrivalMinutes    sql.NullInt64   `db:"call_before_arrival_minutes"`
	RequiresEntryCode           bool            `db:"requires_entry_code"`
	EntryCode                   sql.NullString  `db:"entry_code"`
	CreatedAt                   time.Time       `db:"created_at"`
	UpdatedAt                   time.Time       `db:"updated_at"`

	TotalBookings int             `db:"total_bookings"`
	RatingAvg     sql.NullFloat64 `db:"rating_avg"`
	RatingCount   int             `db:"rating_count"`
}

// Values returns the columns of parkings in the order of the repository's column list.
func (p *Parking) Values() []any {
	return []any{
		p.ID, p.OwnerID, p.Title, p.Description, p.Address, p.Latitude, p.Longitude,
		p.SpotType, p.MaxVehicleSize, p.HourlyRate, p.DailyRate, p.MinimumBookingDurationHours,
		p.EntryInstructions, p.NoOvernightParking, p.OvernightRemovalTime,
		p.RequiresCallBeforeArrival, p.CallBeforeArrivalMinutes, p.RequiresEntryCode, p.EntryCode,
		p.CreatedAt, p.UpdatedAt,
	}
}

// ColumnDest returns scan destinations for the columns Values writes.
func (p *Parking) ColumnDest() []any {
	return []any{
		&p.ID, &p.OwnerID, &p.Title, &p.Description, &p.Address, &p.Latitude, &p.Longitude,
		&p.SpotType, &p.MaxVehicleSize, &p.HourlyRate, &p.DailyRate, &p.MinimumBookingDurationHours,
		&p.EntryInstructions, &p.NoOvernightParking, &p.OvernightRemovalTime,
		&p.RequiresCallBeforeArrival, &p.CallBeforeArrivalMinutes, &p.RequiresEntryCode, &p.EntryCode,
		&p.CreatedAt, &p.UpdatedAt,
	}
}

// ScanDest returns scan destinations for the columns plus the stats.
func (p *Parking) ScanDest() []any {
	return append(p.ColumnDest(), &p.TotalBookings, &p.RatingAvg, &p.RatingCount)
}

// ParkingFromEntity returns the row of a listing.
func ParkingFromEntity(p *aggregate.Parking) *Parking {
	d := &Parking{ //nolint:exhaustruct // stats are read, never written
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
		d.OvernightRemovalTime = p.Rules.OvernightRemovalTime
		d.RequiresCallBeforeArrival = p.Rules.RequiresCallBeforeArrival
		d.CallBeforeArrivalMinutes = intPtrToNullInt64(p.Rules.CallBeforeArrivalMinutes)
		d.RequiresEntryCode = p.Rules.RequiresEntryCode
		d.EntryCode = stringPtrToNullString(p.Rules.EntryCode)
	}

	return d
}

// ToApplication returns the listing with its stats; photos are attached by the service.
func (p *Parking) ToApplication() *appdto.Parking {
	return &appdto.Parking{
		Parking: p.ToEntity(),
		Stats: &appdto.ParkingStats{
			RatingAvg:     nullFloat64ToPtr(p.RatingAvg),
			RatingCount:   p.RatingCount,
			TotalBookings: p.TotalBookings,
		},
		PhotoIDs: nil,
	}
}

// ToEntity returns the listing.
func (p *Parking) ToEntity() *aggregate.Parking {
	var location *entity.Location
	if p.Address.Valid || p.Latitude.Valid || p.Longitude.Valid {
		location = &entity.Location{
			Address:   p.Address.String,
			Latitude:  p.Latitude.Float64,
			Longitude: p.Longitude.Float64,
		}
	}

	return &aggregate.Parking{
		ID:             entity.ParkingID(p.ID),
		OwnerID:        entity.UserID(p.OwnerID),
		Title:          p.Title,
		Description:    nullStringToPtr(p.Description),
		Location:       location,
		SpotType:       entity.SpotType(p.SpotType),
		MaxVehicleSize: entity.VehicleSize(p.MaxVehicleSize),
		Rate: entity.ParkingRate{
			HourlyRate:                  nullFloat64ToPtr(p.HourlyRate),
			DailyRate:                   nullFloat64ToPtr(p.DailyRate),
			MinimumBookingDurationHours: p.MinimumBookingDurationHours,
		},
		Rules: &entity.AccessRules{
			EntryInstructions:         nullStringToPtr(p.EntryInstructions),
			NoOvernightParking:        p.NoOvernightParking,
			OvernightRemovalTime:      p.OvernightRemovalTime,
			RequiresCallBeforeArrival: p.RequiresCallBeforeArrival,
			CallBeforeArrivalMinutes:  nullInt64ToIntPtr(p.CallBeforeArrivalMinutes),
			RequiresEntryCode:         p.RequiresEntryCode,
			EntryCode:                 nullStringToPtr(p.EntryCode),
		},
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}
