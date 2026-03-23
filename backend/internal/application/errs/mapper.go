package errs

import (
	"errors"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
)

func MapRepoError(err error) *AppError {
	switch {
	case errors.Is(err, errs.ErrUserNotFound):
		return ErrUserNotFound("the user with the specified ID does not exist")
	case errors.Is(err, errs.ErrEmailAlreadyExists):
		return ErrEmailAlreadyExists("the provided email is already associated with another account")
	case errors.Is(err, errs.ErrParkingNotFound):
		return ErrParkingNotFound("the parking with the specified ID does not exist")
	case errors.Is(err, errs.ErrParkingPhotoNotFound):
		return ErrParkingPhotoNotFound("the parking photo with the specified ID does not exist")
	case errors.Is(err, errs.ErrUserNotFoundByRefreshToken):
		return ErrInvalidRefreshToken(err)
	default:
		return ErrInternal(
			"an unexpected error occurred while processing the request",
			err,
		)
	}
}
