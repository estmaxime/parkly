package errs

import "errors"

var (
	ErrParkingNotFound             = errors.New("parking not found")
	ErrParkingPhotoNotFound        = errors.New("parking photo not found")
	ErrBookingNotFound             = errors.New("booking not found")
	ErrUserNotFound                = errors.New("user not found")
	ErrEmailAlreadyExists          = errors.New("email already exists")
	ErrUserNotFoundByRefreshToken  = errors.New("user not found by refresh token")
	ErrUserNotFoundByOAuthProvider = errors.New("user not found by OAuth provider")
	ErrInvalidUserRole             = errors.New("invalid user role")
)
