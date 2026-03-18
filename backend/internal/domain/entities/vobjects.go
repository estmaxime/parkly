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
