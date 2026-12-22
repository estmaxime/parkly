package errs

import "errors"

// AppError is a service error: Message is shown to the client, Err is the
// sentinel the handler maps to a status, and ServiceErr is the internal cause.
type AppError struct {
	Message    string
	Err        error
	ServiceErr error
}

// NewAppError returns an AppError.
func NewAppError(message string, err, serviceErr error) *AppError {
	return &AppError{
		Message:    message,
		Err:        err,
		ServiceErr: serviceErr,
	}
}

// Error includes the internal cause, so logs show it; clients only ever see Message.
func (e AppError) Error() string {
	switch {
	case e.Err != nil && e.ServiceErr != nil:
		return e.Err.Error() + ": " + e.ServiceErr.Error()
	case e.Err != nil:
		return e.Err.Error()
	default:
		return e.Message
	}
}

// Unwrap returns the sentinel, or the cause when there is none.
func (e AppError) Unwrap() error {
	if e.Err != nil {
		return e.Err
	}

	return e.ServiceErr
}

// EnsureAppError returns err as an AppError, wrapping unknown errors as internal ones.
func EnsureAppError(message string, err error) *AppError {
	if err == nil {
		return nil
	}

	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}

	return ErrInternal(message, err)
}
