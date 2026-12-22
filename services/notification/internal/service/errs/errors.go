package errs

// ErrInternal is an unexpected failure; err is the cause, which is logged and never shown.
func ErrInternal(msg string, err error) *AppError {
	return NewAppError(msg, ErrorInternal, err)
}

// ErrInvalidInput is a request the service rejects; msg is shown to the client.
func ErrInvalidInput(msg string, err error) *AppError {
	return NewAppError(msg, ErrorInvalidInput, err)
}

// ErrConstraintViolation is a write that conflicts with stored data.
func ErrConstraintViolation(msg string, err error) *AppError {
	return NewAppError(msg, ErrorConstraintViolation, err)
}

// ErrReferencedRowMissing is a write that points at a row that doesn't exist.
func ErrReferencedRowMissing(msg string, err error) *AppError {
	return NewAppError(msg, ErrorReferencedRowMissing, err)
}
