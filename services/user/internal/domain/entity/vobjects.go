package entity

import (
	"fmt"

	"github.com/google/uuid"
)

// UserID identifies a user.
type UserID uuid.UUID

// NewUserID returns a new UserID, a UUIDv7.
func NewUserID() UserID {
	return UserID(uuid.Must(uuid.NewV7()))
}

// NewUserIDFromString parses a UserID in any form uuid.Parse accepts.
func NewUserIDFromString(s string) (UserID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return UserID(uuid.Nil), fmt.Errorf("parse user id: %w", err)
	}

	return UserID(id), nil
}

// String returns the canonical, hyphenated form.
func (u UserID) String() string {
	return uuid.UUID(u).String()
}

// UUID returns the ID as a uuid.UUID.
func (u UserID) UUID() uuid.UUID {
	return uuid.UUID(u)
}
