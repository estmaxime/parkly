// Package entity holds the booking-payment service's value objects.
package entity

import (
	"fmt"

	"github.com/google/uuid"
)

// IDs of a user (user service), a listing (parking-operation) and a booking.
// They are duplicated in each service on purpose, not shared.
type (
	UserID    uuid.UUID
	ParkingID uuid.UUID
	BookingID uuid.UUID
)

// NewUserID returns a new UserID, a UUIDv7.
func NewUserID() UserID {
	return UserID(uuid.Must(uuid.NewV7()))
}

// NewUserIDFromString parses a UserID.
func NewUserIDFromString(s string) (UserID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return UserID(uuid.Nil), fmt.Errorf("parse user id: %w", err)
	}

	return UserID(id), nil
}

// String returns the canonical form of the ID.
func (u UserID) String() string {
	return uuid.UUID(u).String()
}

// UUID returns the ID as a uuid.UUID.
func (u UserID) UUID() uuid.UUID {
	return uuid.UUID(u)
}

// NewParkingID returns a new ParkingID, a UUIDv7.
func NewParkingID() ParkingID {
	return ParkingID(uuid.Must(uuid.NewV7()))
}

// NewParkingIDFromString parses a ParkingID.
func NewParkingIDFromString(s string) (ParkingID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return ParkingID(uuid.Nil), fmt.Errorf("parse parking id: %w", err)
	}

	return ParkingID(id), nil
}

// String returns the canonical form of the ID.
func (p ParkingID) String() string {
	return uuid.UUID(p).String()
}

// UUID returns the ID as a uuid.UUID.
func (p ParkingID) UUID() uuid.UUID {
	return uuid.UUID(p)
}

// NewBookingID returns a new BookingID, a UUIDv7.
func NewBookingID() BookingID {
	return BookingID(uuid.Must(uuid.NewV7()))
}

// NewBookingIDFromString parses a BookingID.
func NewBookingIDFromString(s string) (BookingID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return BookingID(uuid.Nil), fmt.Errorf("parse booking id: %w", err)
	}

	return BookingID(id), nil
}

// String returns the canonical form of the ID.
func (b BookingID) String() string {
	return uuid.UUID(b).String()
}

// UUID returns the ID as a uuid.UUID.
func (b BookingID) UUID() uuid.UUID {
	return uuid.UUID(b)
}
