// Package dto holds the types the service layer takes and returns.
package dto

import (
	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
)

// Caller is the signed-in user a request runs for.
type Caller struct {
	ID    uuid.UUID
	Admin bool
}

// Page is one page of a list.
type Page struct {
	Limit  uint64
	Offset uint64
}

// BookingInfo is a booking as the API returns it.
type BookingInfo struct {
	Booking *aggregate.Booking
	// EntryCode is set only for the booking's driver while the booking is
	// active, and is nil when parking-operation can't be reached.
	EntryCode *string
}

// BookingFilter narrows the admin list. A nil field doesn't filter.
type BookingFilter struct {
	Status    *entity.BookingStatus
	UserID    *entity.UserID
	ParkingID *entity.ParkingID
}
