package entities

import "github.com/google/uuid"

type Session struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	DeviceID  string
	TokenHash string
}

func NewSession(id, userID uuid.UUID, deviceID, tokenHash string) *Session {
	return &Session{ID: id, UserID: userID, DeviceID: deviceID, TokenHash: tokenHash}
}

func (s *Session) validate() error {
	return nil
}
