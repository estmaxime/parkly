package dto

import "github.com/google/uuid"

type DeletedBookingRef struct {
	BookingID uuid.UUID
	UserID    uuid.UUID
}

type DeleteUserResult struct {
	ParkingIDs      []uuid.UUID
	DeletedBookings []DeletedBookingRef
}
