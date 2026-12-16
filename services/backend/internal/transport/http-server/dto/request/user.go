package request

import "github.com/google/uuid"

type UserIDParam struct {
	ID string `param:"id" validate:"required,uuid"`
}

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
	Limit  uint64  `query:"limit"  validate:"omitempty,gte=1"`
	Offset uint64  `query:"offset" validate:"omitempty,gte=0"`
	Search *string `query:"search" validate:"omitempty,max=255"`
	Role   *string `query:"role"   validate:"omitempty,oneof=normal_user parking_owner admin"`
}

type UpdateName struct {
	ID        string `param:"id"       validate:"required,uuid"`
	Firstname string `json:"firstname" validate:"required,min=2,max=50"`
	Lastname  string `json:"lastname"  validate:"required,min=2,max=50"`
}

type DeleteUser struct {
	ID       uuid.UUID `json:"id"       validate:"required"`
	Password string    `json:"password" validate:"required,min=8,max=72"`
}

type AdminDeleteUser struct {
	ID                         string `param:"id" validate:"required,uuid"`
	DeleteListingsWithBookings bool   `query:"delete_listings_with_bookings" json:"delete_listings_with_bookings"`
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
	ID   string `param:"id"  validate:"required,uuid"`
	Role string `json:"role" validate:"required,oneof=normal_user parking_owner"`
}

type UpdateAvatar struct {
	ID string `param:"id" validate:"required,uuid"`
}

type CreateAvatarUploadURL struct {
	ID          string `param:"id"          validate:"required,uuid"`
	ContentType string `json:"content_type" validate:"required"`
}

type ConfirmAvatarUpload struct {
	ID          string `param:"id"          validate:"required,uuid"`
	ContentType string `json:"content_type" validate:"required"`
}
