package errs

import (
	"errors"
	"github.com/PureTeamLead/parkly/internal/infrastructure/storage/postgres/errs"
)

func MapRepoError(err error) *AppError {
	switch {
	case errors.Is(err, errs.ErrUserNotFound):
		return ErrUserNotFound("the user with the specified ID does not exist")
	case errors.Is(err, errs.ErrRefusedToCommunicateWithUsersDB):
		return ErrInternal("failed to communicate with the users database", err)
	//case errors.Is(errs.)
	default:
		return NewAppError(
			"an unexpected error occurred while processing the request",
			ErrorInternal,
			err,
		)
	}
}
