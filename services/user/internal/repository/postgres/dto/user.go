// Package dto holds the rows the Postgres repositories read and write.
package dto

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/user/internal/domain/entity"
)

// User is a users row. Password is NULL for accounts that sign in with a
// provider only.
type User struct {
	ID                uuid.UUID
	Email             string
	Password          *string
	FirstName         string
	LastName          string
	AvatarStorageKey  *string
	AvatarContentType *string
	Role              string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// UserFromEntity returns the row of user.
func UserFromEntity(user *entity.User) *User {
	var password *string
	if user.Password != "" {
		password = &user.Password
	}

	return &User{
		ID:                user.ID.UUID(),
		Email:             user.Email,
		Password:          password,
		FirstName:         user.Firstname,
		LastName:          user.Lastname,
		AvatarStorageKey:  user.AvatarStorageKey,
		AvatarContentType: user.AvatarContentType,
		Role:              user.Role.String(),
		CreatedAt:         user.CreatedAt,
		UpdatedAt:         user.UpdatedAt,
	}
}

// ScanDest returns the fields to scan the user columns into, in their order.
func (u *User) ScanDest() []any {
	return []any{
		&u.ID, &u.Email, &u.Password, &u.FirstName, &u.LastName,
		&u.AvatarStorageKey, &u.AvatarContentType, &u.Role, &u.CreatedAt, &u.UpdatedAt,
	}
}

// ToEntity returns the user the row holds.
func (u *User) ToEntity() (*entity.User, error) {
	role, err := entity.NewUserRoleFromString(u.Role)
	if err != nil {
		return nil, fmt.Errorf("user %s: %w", u.ID, err)
	}

	password := ""
	if u.Password != nil {
		password = *u.Password
	}

	return &entity.User{
		ID:                entity.UserID(u.ID),
		Firstname:         u.FirstName,
		Lastname:          u.LastName,
		Password:          password,
		Email:             u.Email,
		AvatarStorageKey:  u.AvatarStorageKey,
		AvatarContentType: u.AvatarContentType,
		Role:              role,
		CreatedAt:         u.CreatedAt,
		UpdatedAt:         u.UpdatedAt,
	}, nil
}
