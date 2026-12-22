package errs

// ErrValidationFailed is a request the service rejects; msg is shown to the client.
func ErrValidationFailed(msg string) *AppError {
	return NewAppError(msg, ErrorValidationFailed, nil)
}

// ErrInvalidInput is a request whose values the service or the database reject.
func ErrInvalidInput(msg string, err error) *AppError {
	return NewAppError(msg, ErrorInvalidInput, err)
}

// ErrInvalidParkingPricing is a listing that has no rate to price a booking with.
func ErrInvalidParkingPricing(msg string) *AppError {
	return NewAppError(msg, ErrorInvalidParkingPricing, nil)
}

// ErrNotOwner is a caller who may not act on the resource (403).
func ErrNotOwner(msg string) *AppError {
	return NewAppError(msg, ErrorNotOwner, nil)
}

// ErrBookingNotFound is a booking that doesn't exist or is deleted.
func ErrBookingNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorBookingNotFound, nil)
}

// ErrParkingNotFound is a listing that parking-operation doesn't know.
func ErrParkingNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorParkingNotFound, nil)
}

// ErrPaymentNotFound is a payment that doesn't exist.
func ErrPaymentNotFound(msg string) *AppError {
	return NewAppError(msg, ErrorPaymentNotFound, nil)
}

// ErrBookingSlotTaken is a time window another booking of the listing holds.
func ErrBookingSlotTaken(msg string, err error) *AppError {
	return NewAppError(msg, ErrorBookingSlotTaken, err)
}

// ErrStatusChangeNotAllowed is a status change the booking's current status doesn't allow.
func ErrStatusChangeNotAllowed(msg string) *AppError {
	return NewAppError(msg, ErrorStatusChangeNotAllowed, nil)
}

// ErrBookingPaid is a change that only an unpaid booking allows.
func ErrBookingPaid(msg string, err error) *AppError {
	return NewAppError(msg, ErrorBookingPaid, err)
}

// ErrBookingNotPayable is a booking that is paid already, cancelled or rejected.
func ErrBookingNotPayable(msg string) *AppError {
	return NewAppError(msg, ErrorBookingNotPayable, nil)
}

// ErrConcurrentUpdate is a 409: another request changed the resource first, so reload it and try again.
func ErrConcurrentUpdate(msg string, err error) *AppError {
	return NewAppError(msg, ErrorConcurrentUpdate, err)
}

// ErrConstraintViolation is a write that conflicts with stored data.
func ErrConstraintViolation(msg string, err error) *AppError {
	return NewAppError(msg, ErrorConstraintViolation, err)
}

// ErrReferencedRowMissing is a write that points at a row that doesn't exist.
func ErrReferencedRowMissing(msg string, err error) *AppError {
	return NewAppError(msg, ErrorReferencedRowMissing, err)
}

// ErrDependencyUnavailable is a call to another service that can't be made
// now; err is the cause, which is logged and never shown.
func ErrDependencyUnavailable(msg string, err error) *AppError {
	return NewAppError(msg, ErrorDependencyUnavailable, err)
}

// ErrInternal is an unexpected failure; err is the cause, which is logged and never shown.
func ErrInternal(msg string, err error) *AppError {
	return NewAppError(msg, ErrorInternal, err)
}
