package dto

import "github.com/google/uuid"

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

// AuthResult carries issued tokens and identity fields for transport responses.
type AuthResult struct {
	TokenPair TokenPair
	UserID    uuid.UUID
	Role      string
}
