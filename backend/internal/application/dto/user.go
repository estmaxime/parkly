package dto

import (
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID
	Firstname string
	Lastname  string
	Email     string
	Role      string
	Avatar    []byte
	CreatedAt time.Time
	UpdatedAt time.Time
}

func UserEntityToDTO(user *entity.User) *User {
	if user == nil {
		return nil
	}

	return &User{
		ID:        user.ID.UUID(),
		Firstname: user.Firstname,
		Lastname:  user.Lastname,
		Email:     user.Email,
		Role:      user.Role.String(),
		Avatar:    user.Avatar,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
