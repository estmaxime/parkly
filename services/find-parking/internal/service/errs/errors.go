package errs

// ErrInternal is an unexpected failure; err is the cause, which is logged and never shown.
func ErrInternal(msg string, err error) *AppError {
	return NewAppError(msg, ErrorInternal, err)
}

// ErrInvalidInput is a request the service rejects; msg is shown to the client.
func ErrInvalidInput(msg string, err error) *AppError {
	return NewAppError(msg, ErrorInvalidInput, err)
}

// ErrDependencyUnavailable is a request that needs another service which
// can't answer it; msg is shown to the client and err is the cause.
func ErrDependencyUnavailable(msg string, err error) *AppError {
	return NewAppError(msg, ErrorDependencyUnavailable, err)
}
