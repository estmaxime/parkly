package request

import "github.com/google/uuid"

type Register struct {
	Firstname string `json:"firstname" validate:"required,min=2,max=50" example:"John"`
	Lastname  string `json:"lastname"  validate:"required,min=2,max=50" example:"Doe"`
	Password  string `json:"password"  validate:"required,min=8,max=72" example:"StrongPass123"`
	Email     string `json:"email"     validate:"required,email,max=255" format:"email" example:"john.doe@example.com"`
	Role      string `json:"role"      validate:"omitempty,oneof=normal_user parking_owner" example:"normal_user"`
}

type Login struct {
	Email    string `json:"email"    validate:"required,email,max=255" format:"email" example:"john.doe@example.com"`
	Password string `json:"password" validate:"required" example:"StrongPass123"`
}

type UpdateName struct {
	ID        uuid.UUID `json:"id"        validate:"required"`
	Firstname string    `json:"firstname" validate:"required,min=2,max=50"`
	Lastname  string    `json:"lastname"  validate:"required,min=2,max=50"`
}

type DeleteUser struct {
	ID       uuid.UUID `json:"id"       validate:"required"`
	Password string    `json:"password" validate:"required,min=8,max=72"`
}
