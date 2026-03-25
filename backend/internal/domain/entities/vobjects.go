package entities

import "github.com/google/uuid"

type (
	UserID    uuid.UUID
	ParkingID uuid.UUID
	ReviewID  uuid.UUID
)

func NewUserID() UserID {
	return UserID(uuid.New())
}

func NewParkingID() ParkingID {
	return ParkingID(uuid.New())
}

func NewReviewID() ReviewID {
	return ReviewID(uuid.New())
}

func (u UserID) String() string {
	return uuid.UUID(u).String()
}

func (p ParkingID) String() string {
	return uuid.UUID(p).String()
}

func (r ReviewID) String() string {
	return uuid.UUID(r).String()
}

func (u UserID) UUID() uuid.UUID {
	return uuid.UUID(u)
}

func (p ParkingID) UUID() uuid.UUID {
	return uuid.UUID(p)
}

func (r ReviewID) UUID() uuid.UUID {
	return uuid.UUID(r)
}
