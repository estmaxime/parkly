package errs

import (
	"errors"

	"github.com/estmaxime/parkly/services/parking-operation/internal/repository/errs"
)

// MapRepoError turns a repository error into an *AppError.
func MapRepoError(err error) *AppError {
	switch {
	case errors.Is(err, errs.ErrParkingNotFound):
		return ErrParkingNotFound("the parking with the specified ID does not exist")
	case errors.Is(err, errs.ErrParkingPhotoNotFound):
		return ErrParkingPhotoNotFound("the parking photo with the specified ID does not exist")
	case errors.Is(err, errs.ErrReviewAlreadyExists):
		return ErrReviewAlreadyExists("you have already reviewed this parking", err)
	case errors.Is(err, errs.ErrPhotoAlreadyExists):
		return ErrPhotoAlreadyExists("this photo is already attached to the parking", err)
	case errors.Is(err, errs.ErrReviewNotFound):
		return ErrReviewNotFound("the review with the specified ID does not exist")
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
