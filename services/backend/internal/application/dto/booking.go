package dto

import (
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
)

type CreateBookingInput struct {
	ParkingID  string
	UserID     string
	StartTime  time.Time
	EndTime    time.Time
	TotalPrice float64
}

type ChangeBookingStatusInput struct {
	Status string
}

// BookingInfo enriches a booking with parking location and access data.
type BookingInfo struct {
	Booking    *aggregate.Booking
	EntryCode  *string
	Latitude   float64
	Longitude  float64
	RenterName *string
}
