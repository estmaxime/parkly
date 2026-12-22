package errs

import (
	"errors"

	"github.com/estmaxime/parkly/services/notification/internal/repository/errs"
)

// MapRepoError turns a repository error into an *AppError.
func MapRepoError(err error) *AppError {
	switch {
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
