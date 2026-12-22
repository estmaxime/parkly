package errs

import (
	"errors"

	"github.com/estmaxime/parkly/services/user/internal/repository/errs"
)

// MapRepoError turns a repository error into an *AppError.
func MapRepoError(err error) *AppError {
	switch {
	case errors.Is(err, errs.ErrUserNotFound), errors.Is(err, errs.ErrOAuthLinkNotFound):
		return ErrUserNotFound("The user does not exist.")
	case errors.Is(err, errs.ErrEmailAlreadyExists):
		return ErrEmailAlreadyExists("The email is already used by another account.", err)
	case errors.Is(err, errs.ErrSessionNotFound):
		return ErrInvalidRefreshToken(err)
	case errors.Is(err, errs.ErrForeignKeyMissing):
		return ErrReferencedRowMissing("A record the request refers to does not exist.", err)
	case errors.Is(err, errs.ErrConstraintViolation):
		return ErrConstraintViolation("The request conflicts with stored data.", err)
	case errors.Is(err, errs.ErrInvalidInput):
		return ErrInvalidInput("The request contains invalid field values.", err)
	default:
		return ErrInternal("an unexpected error occurred while processing the request", err)
	}
}
