// Package errs holds the sentinels the repositories return; the service layer
// translates them with errs.MapRepoError.
package errs

import (
	"errors"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"
)

var (
	// ErrBookingNotFound is a booking that doesn't exist or is deleted.
	ErrBookingNotFound = errors.New("booking not found")
	// ErrBookingSlotTaken is a booking whose time window another booking of the listing holds:
	// booking_no_overlap, the only exclusion constraint of the schema, or an active booking found on insert.
	ErrBookingSlotTaken = errors.New("booking slot already taken")
	// ErrBookingStatusChanged is a compare-and-set status change that found the booking in another status.
	ErrBookingStatusChanged = errors.New("booking status changed since it was read")
	// ErrBookingPaid is a delete of a booking that has a paid payment.
	ErrBookingPaid = errors.New("booking has a paid payment")
	// ErrPaymentNotFound is a payment that doesn't exist.
	ErrPaymentNotFound = errors.New("payment not found")
	// ErrStripeCustomerNotFound is a user who has no Stripe customer yet.
	ErrStripeCustomerNotFound = errors.New("stripe customer not found")

	// ErrDeadlockDetected is a statement whose transaction Postgres aborted to break a deadlock (40P01,
	// from postgres.TranslatePostgresErr).
	ErrDeadlockDetected = postgres.ErrDeadlockDetected
	// ErrConstraintViolation is a unique constraint the write broke (from postgres.TranslatePostgresErr).
	ErrConstraintViolation = postgres.ErrConstraintViolation
	// ErrForeignKeyMissing is a foreign key to a row that doesn't exist (from postgres.TranslatePostgresErr).
	ErrForeignKeyMissing = postgres.ErrForeignKeyMissing
	// ErrInvalidInput is a check or not-null constraint the write broke (from postgres.TranslatePostgresErr).
	ErrInvalidInput = postgres.ErrInvalidInput
)
