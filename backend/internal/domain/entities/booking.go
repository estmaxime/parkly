package entities

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

// Booking represents a reservation of a parking spot by a user.
type Booking struct {
	ID                  uuid.UUID      `db:"id"`
	ParkingID           uuid.UUID      `db:"parking_id"`
	UserID              uuid.UUID      `db:"user_id"`
	Status              BookingStatus  `db:"status"`
	StartTime           time.Time      `db:"start_time"`
	EndTime             time.Time      `db:"end_time"`
	GateCode            sql.NullString `db:"gate_code"`
	ParkingInstructions sql.NullString `db:"parking_instructions"`
	TotalPrice          float64        `db:"total_price"`
	CreatedAt           time.Time      `db:"created_at"`
	UpdatedAt           time.Time      `db:"updated_at"`
}

func NewBooking(parkingID uuid.UUID, userID uuid.UUID, startTime time.Time, endTime time.Time, gateCode string, parkingInstructions string, totalPrice float64) *Booking {
	return &Booking{
		ID:                  uuid.New(),
		ParkingID:           parkingID,
		UserID:              userID,
		Status:              BookingStatusPending,
		StartTime:           startTime,
		EndTime:             endTime,
		GateCode:            sql.NullString{String: gateCode, Valid: gateCode != ""},
		ParkingInstructions: sql.NullString{String: parkingInstructions, Valid: parkingInstructions != ""},
		TotalPrice:          totalPrice,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}
}
