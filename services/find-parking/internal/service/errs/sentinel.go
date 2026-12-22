// Package errs holds the service's errors: AppError, the sentinels the
// handler maps to HTTP statuses (see transport/http/handler/errors.go), and
// their constructors.
package errs

import "errors"

// Sentinels the handler maps to HTTP statuses.
var (
	ErrorInvalidInput          = errors.New("invalid input")
	ErrorDependencyUnavailable = errors.New("a service this request depends on is unavailable")
	ErrorInternal              = errors.New("internal server error")
)
