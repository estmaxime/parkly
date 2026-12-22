package errs

import "errors"

// Sentinels the handler maps to HTTP statuses (see transport/http/handler/errors.go).
var (
	// ErrorValidationFailed is a request the service rejects (400).
	ErrorValidationFailed = errors.New("validation failed")
	// ErrorInvalidInput is a write the database rejects as invalid (400).
	ErrorInvalidInput = errors.New("invalid input")

	// ErrorWrongPassword is a sign-in with a wrong email or password (401).
	ErrorWrongPassword = errors.New("wrong email or password")
	// ErrorInvalidRefreshToken is a refresh token that is unknown, expired,
	// revoked or was issued to another device (401).
	ErrorInvalidRefreshToken = errors.New("invalid refresh token")
	// ErrorUnauthenticated is a third-party credential that was rejected (401).
	ErrorUnauthenticated = errors.New("authentication failed")

	// ErrorUserNotFound is a user that doesn't exist or was deleted (404).
	ErrorUserNotFound = errors.New("user not found")
	// ErrorAvatarNotFound is a user without an avatar, or an upload that
	// never reached storage (404).
	ErrorAvatarNotFound = errors.New("avatar not found")

	// ErrorEmailAlreadyExists is an email another account uses (409).
	ErrorEmailAlreadyExists = errors.New("email already exists")
	// ErrorConstraintViolation is a write that conflicts with stored data (409).
	ErrorConstraintViolation = errors.New("database constraint violation")
	// ErrorReferencedRowMissing is a write that points at a row that doesn't exist (409).
	ErrorReferencedRowMissing = errors.New("referenced record does not exist")

	// ErrorInternal is an unexpected failure (500).
	ErrorInternal = errors.New("internal server error")
)
