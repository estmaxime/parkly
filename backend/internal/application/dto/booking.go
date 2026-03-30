package dto

import "time"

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
