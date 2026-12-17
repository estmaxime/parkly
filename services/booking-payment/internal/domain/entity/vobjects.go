package entity

import "github.com/google/uuid"

type (
	UserID    uuid.UUID
	ParkingID uuid.UUID
	BookingID uuid.UUID
)

func NewUserID() UserID {
	return UserID(uuid.New())
}

func NewUserIDFromString(s string) (UserID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return UserID(uuid.Nil), err
	}
	return UserID(id), nil
}

func (u UserID) String() string {
	return uuid.UUID(u).String()
}

func (u UserID) UUID() uuid.UUID {
	return uuid.UUID(u)
}

func NewParkingID() ParkingID {
	return ParkingID(uuid.New())
}

func NewParkingIDFromString(s string) (ParkingID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return ParkingID(uuid.Nil), err
	}
	return ParkingID(id), nil
}

func (p ParkingID) String() string {
	return uuid.UUID(p).String()
}

func (p ParkingID) UUID() uuid.UUID {
	return uuid.UUID(p)
}

func NewBookingID() BookingID {
	return BookingID(uuid.New())
}

func NewBookingIDFromString(s string) (BookingID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return BookingID(uuid.Nil), err
	}
	return BookingID(id), nil
}

func (b BookingID) String() string {
	return uuid.UUID(b).String()
}

func (b BookingID) UUID() uuid.UUID {
	return uuid.UUID(b)
}
