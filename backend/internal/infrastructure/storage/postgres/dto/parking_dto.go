package dto

import (
	"database/sql"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"time"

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

func ParkingDBDTOFromEntity(p *entities.Parking) *ParkingDBDTO {
	return &ParkingDBDTO{
		ID:                          p.ID,
		OwnerID:                     p.OwnerID,
		Title:                       p.Title,
		Description:                 stringPtrToNullString(p.Description),
		Address:                     stringPtrToNullString(p.Address),
		Latitude:                    float64PtrToNullFloat64(p.Latitude),
		Longitude:                   float64PtrToNullFloat64(p.Longitude),
		SpotType:                    string(p.SpotType),
		MaxVehicleSize:              string(p.MaxVehicleSize),
		HourlyRate:                  float64PtrToNullFloat64(p.HourlyRate),
		DailyRate:                   float64PtrToNullFloat64(p.DailyRate),
		MinimumBookingDurationHours: p.MinimumBookingDurationHours,
		Rating:                      float64PtrToNullFloat64(p.Rating),
		TotalBookings:               p.TotalBookings,
		EntryInstructions:           stringPtrToNullString(p.EntryInstructions),
		NoOvernightParking:          p.NoOvernightParking,
		OvernightRemovalTime:        ParseTimeOfDay(p.OvernightRemovalTime),
		RequiresCallBeforeArrival:   p.RequiresCallBeforeArrival,
		CallBeforeArrivalMinutes:    int64PtrToNullInt64(p.CallBeforeArrivalMinutes),
		RequiresEntryCode:           p.RequiresEntryCode,
		EntryCode:                   stringPtrToNullString(p.EntryCode),
		CreatedAt:                   p.CreatedAt,
		UpdatedAt:                   p.UpdatedAt,
	}
}

func (d *ParkingDBDTO) ToEntity() *entities.Parking {
	return &entities.Parking{
		ID:                          d.ID,
		OwnerID:                     d.OwnerID,
		Title:                       d.Title,
		Description:                 nullStringToPtr(d.Description),
		Address:                     nullStringToPtr(d.Address),
		Latitude:                    nullFloat64ToPtr(d.Latitude),
		Longitude:                   nullFloat64ToPtr(d.Longitude),
		SpotType:                    entities.SpotType(d.SpotType),
		MaxVehicleSize:              entities.VehicleSize(d.MaxVehicleSize),
		HourlyRate:                  nullFloat64ToPtr(d.HourlyRate),
		DailyRate:                   nullFloat64ToPtr(d.DailyRate),
		MinimumBookingDurationHours: d.MinimumBookingDurationHours,
		Rating:                      nullFloat64ToPtr(d.Rating),
		TotalBookings:               d.TotalBookings,
		EntryInstructions:           nullStringToPtr(d.EntryInstructions),
		NoOvernightParking:          d.NoOvernightParking,
		OvernightRemovalTime:        nullTimeToTimeOfDayPtr(d.OvernightRemovalTime),
		RequiresCallBeforeArrival:   d.RequiresCallBeforeArrival,
		CallBeforeArrivalMinutes:    nullInt64ToPtr(d.CallBeforeArrivalMinutes),
		RequiresEntryCode:           d.RequiresEntryCode,
		EntryCode:                   nullStringToPtr(d.EntryCode),
		CreatedAt:                   d.CreatedAt,
		UpdatedAt:                   d.UpdatedAt,
	}
}

func (d *ParkingDBDTO) Values() []any {
	return []any{
		d.ID,
		d.OwnerID,
		d.Title,
		d.Description,
		d.Address,
		d.Latitude,
		d.Longitude,
		d.SpotType,
		d.MaxVehicleSize,
		d.HourlyRate,
		d.DailyRate,
		d.MinimumBookingDurationHours,
		d.Rating,
		d.TotalBookings,
		d.EntryInstructions,
		d.NoOvernightParking,
		d.OvernightRemovalTime,
		d.RequiresCallBeforeArrival,
		d.CallBeforeArrivalMinutes,
		d.RequiresEntryCode,
		d.EntryCode,
		d.CreatedAt,
		d.UpdatedAt,
	}
}

func (d *ParkingDBDTO) ScanDest() []any {
	return []any{
		&d.ID,
		&d.OwnerID,
		&d.Title,
		&d.Description,
		&d.Address,
		&d.Latitude,
		&d.Longitude,
		&d.SpotType,
		&d.MaxVehicleSize,
		&d.HourlyRate,
		&d.DailyRate,
		&d.MinimumBookingDurationHours,
		&d.Rating,
		&d.TotalBookings,
		&d.EntryInstructions,
		&d.NoOvernightParking,
		&d.OvernightRemovalTime,
		&d.RequiresCallBeforeArrival,
		&d.CallBeforeArrivalMinutes,
		&d.RequiresEntryCode,
		&d.EntryCode,
		&d.CreatedAt,
		&d.UpdatedAt,
	}
}
