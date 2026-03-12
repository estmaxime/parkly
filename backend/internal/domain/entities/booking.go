package entities

import (
	"time"

	"github.com/google/uuid"
)

// Booking represents a reservation of a parking spot by a user.
type Booking struct {
	ID      uuid.UUID
	Parking *Parking
	//Owner               *User
	Status              BookingStatus
	StartTime           time.Time
	EndTime             time.Time
	GateCode            *string
	ParkingInstructions *string
	TotalPrice          float64
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

func NewBooking(
	startTime time.Time,
	endTime time.Time,
	gateCode *string,
	parkingInstructions *string,
	totalPrice float64,
) *Booking {
	return &Booking{
		ID:      uuid.New(),
		Parking: nil,
		//Owner:               nil,
		Status:              BookingStatusPending,
		StartTime:           startTime,
		EndTime:             endTime,
		GateCode:            gateCode,
		ParkingInstructions: parkingInstructions,
		TotalPrice:          totalPrice,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}
}
