// Package errs holds the service's errors: AppError and the sentinels the
// handler maps to HTTP statuses (see transport/http/handler/errors.go).
package errs

import "errors"

// Sentinels answered with 400.
var (
	ErrorValidationFailed      = errors.New("validation failed")
	ErrorInvalidInput          = errors.New("invalid input")
	ErrorInvalidParkingPricing = errors.New("invalid parking pricing details")
)

// ErrorNotOwner is answered with 403.
var ErrorNotOwner = errors.New("the caller may not do this")

// Sentinels answered with 404.
var (
	ErrorBookingNotFound = errors.New("booking not found")
	ErrorParkingNotFound = errors.New("parking listing not found")
	ErrorPaymentNotFound = errors.New("payment not found")
)

// Sentinels answered with 409.
var (
	ErrorBookingSlotTaken       = errors.New("booking slot is already taken")
	ErrorStatusChangeNotAllowed = errors.New("the booking's status does not allow this change")
	ErrorBookingPaid            = errors.New("booking is paid")
	ErrorBookingNotPayable      = errors.New("booking can't be paid")
	ErrorConcurrentUpdate       = errors.New("changed by a concurrent request")
	ErrorConstraintViolation    = errors.New("database constraint violation")
	ErrorReferencedRowMissing   = errors.New("referenced record does not exist")
)

// ErrorDependencyUnavailable is answered with 503: another service couldn't be reached.
var ErrorDependencyUnavailable = errors.New("a service this one depends on is unavailable")

// ErrorInternal is answered with 500.
var ErrorInternal = errors.New("internal server error")
