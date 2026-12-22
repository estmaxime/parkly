package entity

import (
	"time"

	"github.com/google/uuid"
)

// Session is a refresh token issued to one device of a user. Only the token's
// hash is kept.
type Session struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	DeviceID  string
	TokenHash string
	ExpiresAt time.Time
}

// NewSession returns a new session for the user's device that ends at expiresAt.
func NewSession(userID uuid.UUID, deviceID, tokenHash string, expiresAt time.Time) *Session {
	return &Session{
		ID:        uuid.Must(uuid.NewV7()),
		UserID:    userID,
		DeviceID:  deviceID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	}
}
