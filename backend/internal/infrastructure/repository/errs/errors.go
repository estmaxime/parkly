package errs

import "errors"

var (
	ErrParkingNotFound      = errors.New("parking not found")
	ErrParkingPhotoNotFound = errors.New("parking photo not found")
	ErrUserNotFound         = errors.New("user not found")
	ErrEmailAlreadyExists   = errors.New("email already exists")
)
