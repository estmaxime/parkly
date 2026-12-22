package entity

import (
	"fmt"

	"github.com/google/uuid"
)

// UserID is a user service id.
type UserID uuid.UUID

// NewUserID returns a new UserID, a UUIDv7.
func NewUserID() UserID {
	return UserID(uuid.Must(uuid.NewV7()))
}

// NewUserIDFromString parses s as a UserID.
func NewUserIDFromString(s string) (UserID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return UserID(uuid.Nil), fmt.Errorf("parse user id: %w", err)
	}

	return UserID(id), nil
}

// String returns the canonical form of the id.
func (u UserID) String() string {
	return uuid.UUID(u).String()
}

// UUID returns the id as a uuid.UUID.
func (u UserID) UUID() uuid.UUID {
	return uuid.UUID(u)
}
