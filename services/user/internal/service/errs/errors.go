package errs

// ErrValidationFailed is a request the service rejects; msg is shown to the client.
func ErrValidationFailed(msg string, err error) *AppError {
	return NewAppError(msg, ErrorValidationFailed, err)
}

// ErrInvalidInput is a write the database rejects as invalid; msg is shown to the client.
func ErrInvalidInput(msg string, err error) *AppError {
	return NewAppError(msg, ErrorInvalidInput, err)
}

// ErrWrongPassword is a failed email and password sign-in.
func ErrWrongPassword(msg string) *AppError {
	return NewAppError(msg, ErrorWrongPassword, nil)
}

// ErrInvalidRefreshToken is a refresh token that can't be used; err is the cause.
func ErrInvalidRefreshToken(err error) *AppError {
	return NewAppError("The refresh token is unknown, expired, revoked or was issued to another device.",
		ErrorInvalidRefreshToken, err)
}

// ErrUnauthenticated is a third-party credential that was rejected; err is the cause.
func ErrUnauthenticated(msg string, err error) *AppError {
	return NewAppError(msg, ErrorUnauthenticated, err)
}

// ErrUserNotFound is a user that doesn't exist.
func ErrUserNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorUserNotFound, nil)
}

// ErrAvatarNotFound is a missing avatar; err is the cause.
func ErrAvatarNotFound(msg string, err error) *AppError {
	return NewAppError(msg, ErrorAvatarNotFound, err)
}

// ErrEmailAlreadyExists is an email another account uses.
func ErrEmailAlreadyExists(msg string, err error) *AppError {
	return NewAppError(msg, ErrorEmailAlreadyExists, err)
}

// ErrConstraintViolation is a write that conflicts with stored data.
func ErrConstraintViolation(msg string, err error) *AppError {
	return NewAppError(msg, ErrorConstraintViolation, err)
}

// ErrReferencedRowMissing is a write that points at a row that doesn't exist.
func ErrReferencedRowMissing(msg string, err error) *AppError {
	return NewAppError(msg, ErrorReferencedRowMissing, err)
}

// ErrInternal is an unexpected failure; err is the cause, which is logged and never shown.
func ErrInternal(msg string, err error) *AppError {
	return NewAppError(msg, ErrorInternal, err)
}
