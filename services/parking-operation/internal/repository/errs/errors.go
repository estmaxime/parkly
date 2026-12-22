// Package errs holds the sentinels the repositories return; the service layer
// translates them with errs.MapRepoError.
package errs

import (
	"errors"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"
)

var (
	// ErrParkingNotFound is a listing that doesn't exist or is deleted.
	ErrParkingNotFound = errors.New("parking not found")
	// ErrParkingPhotoNotFound is a photo that isn't attached to a listing.
	ErrParkingPhotoNotFound = errors.New("parking photo not found")
	// ErrPhotoAlreadyExists is a photo id that is already stored.
	ErrPhotoAlreadyExists = errors.New("photo already exists")
	// ErrReviewAlreadyExists is a second review of a listing by the same user.
	ErrReviewAlreadyExists = errors.New("review already exists for this user and parking")
	// ErrReviewNotFound is a review that doesn't exist or is deleted.
	ErrReviewNotFound = errors.New("review not found")

	// ErrConstraintViolation is a unique or exclusion constraint the write broke (from postgres.TranslatePostgresErr).
	ErrConstraintViolation = postgres.ErrConstraintViolation
	// ErrForeignKeyMissing is a foreign key to a row that doesn't exist (from postgres.TranslatePostgresErr).
	ErrForeignKeyMissing = postgres.ErrForeignKeyMissing
	// ErrInvalidInput is a check or not-null constraint the write broke (from postgres.TranslatePostgresErr).
	ErrInvalidInput = postgres.ErrInvalidInput
	// ErrDeadlockDetected means Postgres aborted the statement's transaction to break a deadlock (40P01,
	// from postgres.TranslatePostgresErr).
	ErrDeadlockDetected = postgres.ErrDeadlockDetected
)
