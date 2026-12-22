package entity

import (
	"fmt"
	"time"

	"github.com/estmaxime/parkly/services/user/internal/domain/errs"
)

// User is an account. Password is the bcrypt hash, empty for accounts that
// sign in through a provider only.
type User struct {
	ID        UserID
	Firstname string
	Lastname  string
	Password  string
	Email     string
	// AvatarStorageKey and AvatarContentType are both set or both nil.
	AvatarStorageKey  *string
	AvatarContentType *string
	Role              UserRole
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// NewUser returns a user who signs in with a password hash.
func NewUser(firstname, lastname, password, email string, role UserRole) (*User, error) {
	const op = "entities.NewUser"

	u := &User{
		ID:        NewUserID(),
		Firstname: firstname,
		Lastname:  lastname,
		Password:  password,
		Email:     email,
		Role:      role,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),

		AvatarStorageKey:  nil,
		AvatarContentType: nil,
	}

	if err := u.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return u, nil
}

// NewOAuthUser returns a user who signs in through a provider only, without
// a password.
func NewOAuthUser(firstname, lastname, email string, role UserRole) (*User, error) {
	const op = "entities.NewOAuthUser"

	u := &User{
		ID:        NewUserID(),
		Firstname: firstname,
		Lastname:  lastname,
		Password:  "",
		Email:     email,
		Role:      role,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),

		AvatarStorageKey:  nil,
		AvatarContentType: nil,
	}

	if err := u.validateOAuth(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return u, nil
}

// UpdateFirstname changes the first name.
func (u *User) UpdateFirstname(firstname string) error {
	u.Firstname = firstname
	u.UpdatedAt = time.Now()

	return u.validate()
}

// UpdateLastname changes the last name.
func (u *User) UpdateLastname(lastname string) error {
	u.Lastname = lastname
	u.UpdatedAt = time.Now()

	return u.validate()
}

// UpdateEmail changes the email.
func (u *User) UpdateEmail(email string) error {
	u.Email = email
	u.UpdatedAt = time.Now()

	return u.validate()
}

// UpdatePassword changes the password hash.
func (u *User) UpdatePassword(password string) error {
	u.Password = password
	u.UpdatedAt = time.Now()

	return u.validate()
}

// UpdateAvatar points the user at an avatar image already stored under storageKey.
func (u *User) UpdateAvatar(storageKey, contentType string) error {
	if contentType == "" {
		return errs.ErrInvalidContentType
	}

	if !isAvatarContentType(contentType) {
		return errs.ErrUnsupportedContentType
	}

	if storageKey == "" {
		return errs.ErrInvalidStorageKey
	}

	u.AvatarStorageKey = &storageKey
	u.AvatarContentType = &contentType
	u.UpdatedAt = time.Now()

	return nil
}

// RemoveAvatar clears the avatar. Deleting the stored image is up to the caller.
func (u *User) RemoveAvatar() {
	u.AvatarStorageKey = nil
	u.AvatarContentType = nil
	u.UpdatedAt = time.Now()
}

func (u *User) validateOAuth() error {
	if u.Firstname == "" {
		return errs.ErrEmptyFirstName
	}

	if u.Lastname == "" {
		return errs.ErrEmptyLastName
	}

	if u.Email == "" {
		return errs.ErrEmptyEmail
	}

	return nil
}

func (u *User) validate() error {
	if u.Firstname == "" {
		return errs.ErrEmptyFirstName
	}

	if u.Lastname == "" {
		return errs.ErrEmptyLastName
	}

	if u.Email == "" {
		return errs.ErrEmptyEmail
	}

	if u.Password == "" {
		return errs.ErrEmptyPasswordHash
	}

	return nil
}

// isAvatarContentType reports whether contentType is an image format accepted as an avatar.
func isAvatarContentType(contentType string) bool {
	switch contentType {
	case "image/jpeg", "image/jpg", "image/png", "image/gif", "image/webp":
		return true
	default:
		return false
	}
}
