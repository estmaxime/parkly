package postgres

import (
	"errors"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// The sentinels TranslatePostgresErr returns. Each service's repository/errs aliases
// them under its own names, so its errs.MapRepoError maps them like its other
// repository errors.
var (
	// ErrConstraintViolation is a unique or exclusion constraint the write broke.
	ErrConstraintViolation = errors.New("database constraint violation")
	// ErrForeignKeyMissing is a foreign key to a row that doesn't exist.
	ErrForeignKeyMissing = errors.New("referenced row does not exist")
	// ErrInvalidInput is a check or not-null constraint the write broke.
	ErrInvalidInput = errors.New("invalid input for database operation")
	// ErrDeadlockDetected means Postgres aborted the statement's transaction to break a deadlock (40P01).
	ErrDeadlockDetected = errors.New("transaction aborted to break a deadlock")
)

// TranslatePostgresErr returns the sentinel for the category of a Postgres error, or
// err itself when it isn't one of them (callers then wrap it with
// fmt.Errorf). nil stays nil.
//
// A repository that gives one constraint a meaning of its own, such as an
// EXCLUDE constraint that means "slot taken", checks for it first and calls
// TranslatePostgresErr for the rest.
func TranslatePostgresErr(err error) error {
	switch {
	case err == nil:
		return nil
	case ExclusionViolation(err), UniqueConstraintViolation(err):
		return ErrConstraintViolation
	case ForeignKeyViolation(err):
		return ErrForeignKeyMissing
	case CheckViolation(err), NotNullViolation(err):
		return ErrInvalidInput
	case DeadlockDetected(err):
		return ErrDeadlockDetected
	default:
		return err
	}
}

// UniqueConstraintViolation reports whether err is a unique_violation.
func UniqueConstraintViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation
}

// ExclusionViolation reports whether err is an exclusion_violation, such as an EXCLUDE overlap.
func ExclusionViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgerrcode.ExclusionViolation
}

// ForeignKeyViolation reports whether err is a foreign_key_violation.
func ForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgerrcode.ForeignKeyViolation
}

// CheckViolation reports whether err is a check_violation.
func CheckViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgerrcode.CheckViolation
}

// NotNullViolation reports whether err is a not_null_violation.
func NotNullViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgerrcode.NotNullViolation
}

// DeadlockDetected reports whether err is a deadlock_detected: Postgres aborted
// the transaction to break a deadlock (40P01). Retrying the transaction may succeed.
func DeadlockDetected(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgerrcode.DeadlockDetected
}

// NoRowsFound reports whether err means the query matched no row.
func NoRowsFound(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}
