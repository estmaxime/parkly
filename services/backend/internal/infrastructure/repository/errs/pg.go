package errs

import (
	"github.com/estmaxime/parkly/pkg/storage/postgres"
)

// TranslatePG converts a raw pgconn error into a repository-level sentinel
// when the PostgreSQL error code maps to a known category. It is a catch-all
// used after specific constraint checks (unique-by-name, etc.) did not match.
// Returning the original error is the fallback — callers should wrap with
// fmt.Errorf on the uncategorised path.
func TranslatePG(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case postgres.ExclusionViolation(err):
		// Only exclusion constraint in schema is booking_no_overlap.
		return ErrBookingSlotTaken
	case postgres.ForeignKeyViolation(err):
		return ErrForeignKeyMissing
	case postgres.CheckViolation(err):
		return ErrInvalidInput
	case postgres.NotNullViolation(err):
		return ErrInvalidInput
	case postgres.UniqueConstraintViolation(err):
		return ErrConstraintViolation
	case postgres.DeadlockDetected(err):
		return ErrDeadlockDetected
	}
	return err
}
