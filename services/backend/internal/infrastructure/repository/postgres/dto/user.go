package dto

import (
	"database/sql"
	application "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/google/uuid"
	"time"
)

type UserDTO struct {
	ID               uuid.UUID           `db:"id"`
	Email            string              `db:"email"`
	Password         string              `db:"password"`
	FirstName        string              `db:"first_name"`
	LastName         string              `db:"last_name"`
	Role             string              `db:"role"`
	PhotoID          sql.Null[uuid.UUID] `db:"avatar"`
	StripeCustomerID *string             `db:"stripe_customer_id"`
	CreatedAt        time.Time           `db:"created_at"`
	UpdatedAt        time.Time           `db:"updated_at"`
}

type UserFilterDTO struct {
	SearchQuery *string
	Role        *string
}

func FromUserEntity(u *entity.User) *UserDTO {
	photoID := uuid.Nil
	if u.PhotoID != nil {
		photoID = *u.PhotoID
	}

	return &UserDTO{
		ID:               u.ID.UUID(),
		Email:            u.Email,
		Password:         u.Password,
		FirstName:        u.Firstname,
		LastName:         u.Lastname,
		Role:             u.Role.String(),
		PhotoID:          sql.Null[uuid.UUID]{Valid: u.PhotoID != nil && u.PhotoID != &uuid.Nil, V: photoID},
		StripeCustomerID: u.StripeCustomerID,
		CreatedAt:        u.CreatedAt,
		UpdatedAt:        u.UpdatedAt,
	}
}

func (u *UserDTO) ToEntity() (*entity.User, error) {
	role, err := entity.NewUserRoleFromString(u.Role)
	if err != nil {
		return nil, err
	}

	var photoID *uuid.UUID
	if u.PhotoID.Valid {
		photoID = &u.PhotoID.V
	}

	return &entity.User{
		ID:               entity.UserID(u.ID),
		Email:            u.Email,
		Password:         u.Password,
		Firstname:        u.FirstName,
		Role:             role,
		Lastname:         u.LastName,
		PhotoID:          photoID,
		StripeCustomerID: u.StripeCustomerID,
		CreatedAt:        u.CreatedAt,
		UpdatedAt:        u.UpdatedAt,
	}, nil
}

func UserFilterDTOFromApplicationFilter(f *application.UserFilter) *UserFilterDTO {
	return &UserFilterDTO{
		SearchQuery: f.SearchQuery,
		Role:        f.Role,
	}
}

func (f *UserFilterDTO) ToApplicationFilter() *application.UserFilter {
	return &application.UserFilter{
		SearchQuery: f.SearchQuery,
		Role:        f.Role,
	}
}
