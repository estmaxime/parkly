package entity

import (
	"fmt"
	"github.com/PureTeamLead/parkly/internal/domain/errs"
	"github.com/google/uuid"
	"time"
)

type User struct {
	ID               UserID
	Firstname        string
	Lastname         string
	Password         string
	Email            string
	PhotoID          *uuid.UUID
	Role             UserRole
	StripeCustomerID *string
	CreatedAt        time.Time
	UpdatedAt        time.Time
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

func (u *User) UpdatePhotoID(photoID *uuid.UUID) {
	u.PhotoID = photoID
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
