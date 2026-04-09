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
	ErrPhotoNotFound               = errors.New("photo not found")
	ErrReviewAlreadyExists         = errors.New("review already exists for this user and parking")
	ErrReviewNotFound              = errors.New("review not found")
	ErrPhotoAlreadyExists          = errors.New("photo already exists for this parking listing with the same sort order")
)
