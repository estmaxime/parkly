// Package dto holds what the user service takes and returns.
package dto

import (
	"io"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/user/internal/domain/entity"
)

// User is a user's profile as the service returns it. It never carries the
// password hash or the avatar's storage key.
type User struct {
	ID        uuid.UUID
	Firstname string
	Lastname  string
	Email     string
	Role      string
	HasAvatar bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// UserFromEntity returns the profile of user.
func UserFromEntity(user *entity.User) *User {
	return &User{
		ID:        user.ID.UUID(),
		Firstname: user.Firstname,
		Lastname:  user.Lastname,
		Email:     user.Email,
		Role:      user.Role.String(),
		HasAvatar: user.AvatarStorageKey != nil,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

// UserFilter narrows the admin user list. Nil fields don't filter.
type UserFilter struct {
	// Search matches the first name, last name or email, case-insensitively.
	Search *string
	Role   *string
}

// NameUpdate is a partial name change: nil fields keep their value.
type NameUpdate struct {
	Firstname *string
	Lastname  *string
}

// Registration is a sign-up with email and password.
type Registration struct {
	Firstname string
	Lastname  string
	Email     string
	Password  string
	// Role is normal_user or parking_owner; empty means normal_user.
	Role     string
	DeviceID string
}

// AuthResult is what a sign-in returns: a token pair and who it is for.
type AuthResult struct {
	AccessToken  string
	RefreshToken string
	UserID       uuid.UUID
	Role         string
}

// UserDeleted is what the other services are told when an account is deleted. The email and
// first name can't be looked up any more, and an email confirms the deletion.
type UserDeleted struct {
	UserID    uuid.UUID
	Email     string
	Firstname string
	ByAdmin   bool
}

// GoogleIdentity is the account a verified Google ID token describes.
type GoogleIdentity struct {
	Subject       string
	Email         string
	EmailVerified bool
	GivenName     string
	FamilyName    string
}

// AvatarFile is an avatar image being read from storage. The caller closes Body.
type AvatarFile struct {
	Body        io.ReadCloser
	ContentType string
	// Size is the length in bytes, or 0 when storage didn't say.
	Size int64
}
