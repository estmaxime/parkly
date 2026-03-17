package request

import "github.com/google/uuid"

type Register struct {
	Firstname string `json:"firstname" validate:"required,min=3,max=50,alphanum"`
	Lastname  string `json:"lastname" validate:"required,min=3,max=50,alphanum"`
	Password  string `json:"password" validate:"required,min=8,max=72"`
	Email     string `json:"email"    validate:"required,email,max=255"`
	IsAdmin   bool   `json:"is_admin"`
}

type Login struct {
	ID       uuid.UUID `json:"id"`
	Email    string    `json:"email" validate:"required,email,max=255"`
	Password string    `json:"password" validate:"required,min=8,max=72"`
}

type UpdateUserInfo struct {
	ID          uuid.UUID `json:"id"           validate:"required,uuid4"`
	Username    string    `json:"username"     validate:"omitempty,min=3,max=50,alphanum"`
	OldPassword string    `json:"old_password" validate:"required,min=8,max=72"`
	NewPassword string    `json:"new_password" validate:"omitempty,min=8,max=72,nefield=OldPassword"`
	Email       string    `json:"email"        validate:"omitempty,email,max=255"`
	Role        string    `json:"role"         validate:"omitempty,oneof=user admin owner"`
}

type DeleteUser struct {
	ID       uuid.UUID `json:"id"       validate:"required,uuid4"`
	Password string    `json:"password" validate:"required,min=8,max=72"`
}
