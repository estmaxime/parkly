package errs

import "errors"

var (
	ErrInvalidEmail      = errors.New("invalid email format")
	ErrLowPasswordLength = errors.New("password must be at least 8 characters long")
	ErrCommonPassword    = errors.New("password is too common")
)
