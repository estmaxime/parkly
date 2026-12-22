// Package errs holds the sentinels the repositories return; the service layer
// translates them with errs.MapRepoError.
package errs

import (
	"github.com/estmaxime/parkly/services/shared/storage/postgres"
)

var (
	// ErrConstraintViolation is a unique or exclusion constraint the write broke (from postgres.TranslatePostgresErr).
	ErrConstraintViolation = postgres.ErrConstraintViolation
	// ErrForeignKeyMissing is a foreign key to a row that doesn't exist (from postgres.TranslatePostgresErr).
	ErrForeignKeyMissing = postgres.ErrForeignKeyMissing
	// ErrInvalidInput is a check or not-null constraint the write broke (from postgres.TranslatePostgresErr).
	ErrInvalidInput = postgres.ErrInvalidInput
)
