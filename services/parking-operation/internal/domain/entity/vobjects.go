package entity

import "github.com/google/uuid"

type (
	// UserID is a user service id.
	UserID uuid.UUID
	// ParkingID is a listing id.
	ParkingID uuid.UUID
	// ReviewID is a review id.
	ReviewID uuid.UUID
)

// NewUserID returns a new UserID, a UUIDv7.
func NewUserID() UserID {
	return UserID(uuid.Must(uuid.NewV7()))
}

// NewUserIDFromString parses a UserID.
func NewUserIDFromString(s string) (UserID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return UserID(uuid.Nil), err
	}

	return UserID(id), nil
}

// String returns the id as a string.
func (u UserID) String() string {
	return uuid.UUID(u).String()
}

// UUID returns the id as a uuid.UUID.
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
		return ParkingID(uuid.Nil), err
	}

	return ParkingID(id), nil
}

// String returns the id as a string.
func (p ParkingID) String() string {
	return uuid.UUID(p).String()
}

// UUID returns the id as a uuid.UUID.
func (p ParkingID) UUID() uuid.UUID {
	return uuid.UUID(p)
}

// NewReviewID returns a new ReviewID, a UUIDv7.
func NewReviewID() ReviewID {
	return ReviewID(uuid.Must(uuid.NewV7()))
}

// NewReviewIDFromString parses a ReviewID.
func NewReviewIDFromString(s string) (ReviewID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return ReviewID(uuid.Nil), err
	}

	return ReviewID(id), nil
}

// String returns the id as a string.
func (r ReviewID) String() string {
	return uuid.UUID(r).String()
}

// UUID returns the id as a uuid.UUID.
func (r ReviewID) UUID() uuid.UUID {
	return uuid.UUID(r)
}
