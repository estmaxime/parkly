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

type GetAllUsers struct {
	Limit  uint64  `json:"limit" query:"limit" validate:"required,gte=1"`
	Offset uint64  `json:"offset" query:"offset" validate:"gte=0"`
	Search *string `json:"search" query:"search" validate:"omitempty,max=255"`
	Role   *string `json:"role" query:"role" validate:"omitempty,oneof=normal_user parking_owner admin"`
}

type UpdateName struct {
	Firstname string `json:"firstname" validate:"required,min=2,max=50"`
	Lastname  string `json:"lastname"  validate:"required,min=2,max=50"`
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

type UpdateUserRole struct {
	Role string `json:"role" validate:"required,oneof=normal_user parking_owner"`
}

type CreateAvatarUploadURL struct {
	ContentType string `json:"content_type" validate:"required"`
}

type ConfirmAvatarUpload struct {
	ContentType string `json:"content_type" validate:"required"`
}
