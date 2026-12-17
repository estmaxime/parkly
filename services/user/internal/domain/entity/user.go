package entity

import (
	"fmt"
	"time"

	"github.com/estmaxime/parkly/services/user/internal/domain/errs"
)

// avatarContentTypes are the image formats accepted as avatars.
var avatarContentTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/gif":  true,
	"image/jpg":  true,
	"image/webp": true,
}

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

func NewUser(firstname, lastname string, password string, email string, role UserRole) (*User, error) {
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
	}

	if err := u.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return u, nil
}

func (u *User) UpdateFirstname(firstname string) error {
	u.Firstname = firstname
	u.UpdatedAt = time.Now()
	return u.validate()
}

func (u *User) UpdateLastname(lastname string) error {
	u.Lastname = lastname
	u.UpdatedAt = time.Now()
	return u.validate()
}

func (u *User) UpdateEmail(email string) error {
	u.Email = email
	u.UpdatedAt = time.Now()
	return u.validate()
}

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
	if !avatarContentTypes[contentType] {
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
	}

	if err := u.validateOAuth(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return u, nil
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
