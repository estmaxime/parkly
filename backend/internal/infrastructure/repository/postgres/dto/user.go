package dto

import (
	"database/sql"
	application "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/google/uuid"
	"time"
)

type UserDTO struct {
	ID        uuid.UUID              `db:"id"`
	Email     string                 `db:"email"`
	Password  string                 `db:"password"`
	FirstName string                 `db:"first_name"`
	LastName  string                 `db:"last_name"`
	Role      string                 `db:"role"`
	Avatar    sql.Null[sql.RawBytes] `db:"avatar"`
	CreatedAt time.Time              `db:"created_at"`
	UpdatedAt time.Time              `db:"updated_at"`
	DeletedAt sql.NullTime           `db:"deleted_at"`
}

type UserFilterDTO struct {
	SearchQuery *string
	Role        *string
}

func FromUserEntity(u *entities.User) *UserDTO {
	return &UserDTO{
		ID:        u.ID.UUID(),
		Email:     u.Email,
		Password:  u.Password,
		FirstName: u.Firstname,
		LastName:  u.Lastname,
		Role:      u.Role.String(),
		Avatar:    sql.Null[sql.RawBytes]{Valid: len(u.Avatar) > 0, V: u.Avatar},
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

func (u *UserDTO) ToEntity() (*entities.User, error) {
	role, err := entities.NewUserRoleFromString(u.Role)
	if err != nil {
		return nil, err
	}

	return &entities.User{
		ID:        entities.UserID(u.ID),
		Email:     u.Email,
		Password:  u.Password,
		Firstname: u.FirstName,
		Role:      role,
		Lastname:  u.LastName,
		Avatar:    u.Avatar.V,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}, nil
}

func UserFilterDTOFromApplicationFilter(f *application.UserFilter) *UserFilterDTO {
	var role *string
	if f.Role != nil {
		r := (*f.Role).String()
		role = &r
	}

	return &UserFilterDTO{
		SearchQuery: f.SearchQuery,
		Role:        role,
	}
}

func (f *UserFilterDTO) ToApplicationFilter() *application.UserFilter {
	var role *entities.UserRole
	if f.Role != nil {
		r, err := entities.NewUserRoleFromString(*f.Role)
		if err == nil {
			role = &r
		}
	}

	return &application.UserFilter{
		SearchQuery: f.SearchQuery,
		Role:        role,
	}
}
