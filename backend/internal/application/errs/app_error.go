package errs

import "errors"

type AppError struct {
	Message    string
	Err        error
	ServiceErr error
}

func NewAppError(message string, err error, serviceErr error) *AppError {
	return &AppError{
		Message:    message,
		Err:        err,
		ServiceErr: serviceErr,
	}
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	if e.Err != nil {
		return e.Err
	}
	return e.ServiceErr
}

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
