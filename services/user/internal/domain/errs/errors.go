package errs

import "errors"

// User errors.
var (
	ErrInvalidUserRole   = errors.New("invalid user role")
	ErrEmptyFirstName    = errors.New("first name cannot be empty")
	ErrEmptyLastName     = errors.New("last name cannot be empty")
	ErrEmptyEmail        = errors.New("email cannot be empty")
	ErrEmptyPasswordHash = errors.New("password cannot be empty")
)

// Avatar errors.
var (
	ErrUnsupportedContentType = errors.New("unsupported content type of image")
	ErrInvalidContentType     = errors.New("invalid content type: must be a valid MIME type")
	ErrInvalidStorageKey      = errors.New("invalid storage key")
)
