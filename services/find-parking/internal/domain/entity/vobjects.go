package entity

import "github.com/google/uuid"

type (
	ParkingID uuid.UUID
)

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
