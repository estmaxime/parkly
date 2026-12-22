package errs

import (
	"errors"

	"github.com/estmaxime/parkly/services/booking-payment/internal/repository/errs"
)

// MapRepoError turns a repository error into an *AppError. An error that is
// already an *AppError, such as one from a client of another service, is
// returned unchanged.
func MapRepoError(err error) *AppError {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}

	switch {
	case errors.Is(err, errs.ErrBookingNotFound):
		return ErrBookingNotFound("the booking with the specified ID does not exist")
	case errors.Is(err, errs.ErrPaymentNotFound):
		return ErrPaymentNotFound("the payment with the specified ID does not exist")
	case errors.Is(err, errs.ErrBookingSlotTaken):
		return ErrBookingSlotTaken("the selected time slot is already booked for this parking", err)
	case errors.Is(err, errs.ErrBookingPaid):
		return ErrBookingPaid("the booking is paid: cancel it instead, so the payment is refunded", err)
	case errors.Is(err, errs.ErrBookingStatusChanged):
		return ErrConcurrentUpdate("the booking was changed by another request; reload it and try again", err)
	case errors.Is(err, errs.ErrDeadlockDetected):
		return ErrConcurrentUpdate("the request collided with another one; try again", err)
	case errors.Is(err, errs.ErrForeignKeyMissing):
		return ErrReferencedRowMissing("referenced record does not exist", err)
	case errors.Is(err, errs.ErrConstraintViolation):
		return ErrConstraintViolation("the request conflicts with stored data", err)
	case errors.Is(err, errs.ErrInvalidInput):
		return ErrInvalidInput("the request contains invalid field values", err)
	default:
		return ErrInternal("an unexpected error occurred while processing the request", err)
	}
}
