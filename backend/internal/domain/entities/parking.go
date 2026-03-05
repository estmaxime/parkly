package entities

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

// Parking represents a rentable parking spot listed by an owner.
type Parking struct {
	ID                          uuid.UUID       `db:"id"`
	OwnerID                     uuid.UUID       `db:"owner_id"`
	Title                       string          `db:"title"`
	Description                 sql.NullString  `db:"description"`
	Address                     sql.NullString  `db:"address"`
	Latitude                    sql.NullFloat64 `db:"latitude"`
	Longitude                   sql.NullFloat64 `db:"longitude"`
	SpotType                    SpotType        `db:"spot_type"`
	MaxVehicleSize              VehicleSize     `db:"max_vehicle_size"`
	HourlyRate                  sql.NullFloat64 `db:"hourly_rate"`
	DailyRate                   sql.NullFloat64 `db:"daily_rate"`
	MinimumBookingDurationHours int             `db:"minimum_booking_duration_hours"`
	Rating                      sql.NullFloat64 `db:"rating"`
	TotalBookings               int             `db:"total_bookings"`
	EntryInstructions           sql.NullString  `db:"entry_instructions"`
	NoOvernightParking          bool            `db:"no_overnight_parking"`
	OvernightRemovalTime        sql.NullString  `db:"overnight_removal_time"`
	RequiresCallBeforeArrival   bool            `db:"requires_call_before_arrival"`
	CallBeforeArrivalMinutes    sql.NullInt64   `db:"call_before_arrival_minutes"`
	RequiresEntryCode           bool            `db:"requires_entry_code"`
	EntryCode                   sql.NullString  `db:"entry_code"`
	CreatedAt                   time.Time       `db:"created_at"`
	UpdatedAt                   time.Time       `db:"updated_at"`
}
