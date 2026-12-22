package errs

import (
	"errors"

	"github.com/estmaxime/parkly/internal/infrastructure/repository/errs"
)

func MapRepoError(err error) *AppError {
	switch {
	case errors.Is(err, errs.ErrUserNotFound):
		return ErrUserNotFound("the user with the specified ID does not exist")
	case errors.Is(err, errs.ErrEmailAlreadyExists):
		return ErrEmailAlreadyExists("the provided email is already associated with another account", err)
	case errors.Is(err, errs.ErrParkingNotFound):
		return ErrParkingNotFound("the parking with the specified ID does not exist")
	case errors.Is(err, errs.ErrParkingPhotoNotFound):
		return ErrParkingPhotoNotFound("the parking photo with the specified ID does not exist")
	case errors.Is(err, errs.ErrUserNotFoundByRefreshToken):
		return ErrInvalidRefreshToken(err)
	case errors.Is(err, errs.ErrUserNotFoundByOAuthProvider):
		return ErrUserNotFound("user not found by oauth provider")
	case errors.Is(err, errs.ErrBookingNotFound):
		return ErrBookingNotFound("the booking with the specified ID does not exist")
	case errors.Is(err, errs.ErrBookingSlotTaken):
		return ErrBookingSlotTaken("the selected time slot is already booked for this parking", err)
	case errors.Is(err, errs.ErrBookingStatusChanged):
		return ErrConcurrentUpdate("the booking was changed by another request; reload it and try again", err)
	case errors.Is(err, errs.ErrOpenBookingsLeft):
		return ErrConcurrentUpdate("a booking changed while the account was being deleted; try again", err)
	case errors.Is(err, errs.ErrDeadlockDetected):
		return ErrConcurrentUpdate("the request collided with another one; try again", err)
	case errors.Is(err, errs.ErrReviewAlreadyExists):
		return ErrReviewAlreadyExists("review for this parking by the user already exists", err)
	case errors.Is(err, errs.ErrPhotoAlreadyExists):
		return ErrPhotoAlreadyExists("photo is already attached to this parking listing", err)
	case errors.Is(err, errs.ErrInvalidUserRole):
		return ErrInvalidUserRole("the provided user role is invalid")
	case errors.Is(err, errs.ErrReviewNotFound):
		return ErrReviewNotFound("the review with the specified ID does not exist")
	case errors.Is(err, errs.ErrPhotoNotFound):
		return ErrPhotoNotFound("the photo with the specified ID does not exist")
	case errors.Is(err, errs.ErrPaymentNotFound):
		return ErrPaymentNotFound("the payment with the specified ID does not exist")
	case errors.Is(err, errs.ErrStripeEventNotFound):
		return ErrStripeEventNotFound("the stripe event with the specified ID has not been processed")
	case errors.Is(err, errs.ErrConversationNotFound):
		return ErrConversationNotFound("the conversation with the specified ID does not exist")
	case errors.Is(err, errs.ErrMessageNotFound):
		return ErrMessageNotFound("the message with the specified ID does not exist")
	case errors.Is(err, errs.ErrForeignKeyMissing):
		return ErrReferencedRowMissing("referenced record does not exist", err)
	case errors.Is(err, errs.ErrConstraintViolation):
		return ErrConstraintViolation("the request violates a uniqueness constraint", err)
	case errors.Is(err, errs.ErrInvalidInput):
		return ErrInvalidInput("the request contains invalid field values", err)
	default:
		return ErrInternal(
			"an unexpected error occurred while processing the request",
			err,
		)
	}
}
