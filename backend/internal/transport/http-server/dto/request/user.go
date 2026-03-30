package request

import "github.com/google/uuid"

type Register struct {
	Firstname string `json:"firstname" validate:"required,min=2,max=50"`
	Lastname  string `json:"lastname"  validate:"required,min=2,max=50"`
	Password  string `json:"password"  validate:"required,min=8,max=72"`
	Email     string `json:"email"     validate:"required,email,max=255"`
	Role      string `json:"role"      validate:"omitempty,oneof=normal_user parking_owner"`
	DeviceID  string `json:"device_id" validate:"required,max=255"`
}

type Login struct {
	Email    string `json:"email"     validate:"required,email,max=255"`
	Password string `json:"password"  validate:"required"`
	DeviceID string `json:"device_id" validate:"required,max=255"`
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

type RefreshTokens struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
	DeviceID     string `json:"device_id"     validate:"required,max=255"`
}

type Logout struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
	DeviceID     string `json:"device_id"     validate:"required,max=255"`
}
