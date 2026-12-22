package errs_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/estmaxime/parkly/internal/infrastructure/repository/errs"
)

func pgErr(code string) *pgconn.PgError { return &pgconn.PgError{Code: code} }

func TestTranslatePG_NilReturnsNil(t *testing.T) {
	t.Parallel()
	if got := errs.TranslatePG(nil); got != nil {
		t.Fatalf("expected nil, got %v", got)
	}
}

func TestTranslatePG_ExclusionViolation(t *testing.T) {
	t.Parallel()
	got := errs.TranslatePG(pgErr(pgerrcode.ExclusionViolation))
	if !errors.Is(got, errs.ErrBookingSlotTaken) {
		t.Fatalf("expected ErrBookingSlotTaken, got %v", got)
	}
}

func TestTranslatePG_DeadlockDetected(t *testing.T) {
	t.Parallel()

	got := errs.TranslatePG(pgErr(pgerrcode.DeadlockDetected))
	if !errors.Is(got, errs.ErrDeadlockDetected) {
		t.Fatalf("expected ErrDeadlockDetected, got %v", got)
	}
}

func TestTranslatePG_ForeignKeyViolation(t *testing.T) {
	t.Parallel()
	got := errs.TranslatePG(pgErr(pgerrcode.ForeignKeyViolation))
	if !errors.Is(got, errs.ErrForeignKeyMissing) {
		t.Fatalf("expected ErrForeignKeyMissing, got %v", got)
	}
}

func TestTranslatePG_CheckViolation(t *testing.T) {
	t.Parallel()
	got := errs.TranslatePG(pgErr(pgerrcode.CheckViolation))
	if !errors.Is(got, errs.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", got)
	}
}

func TestTranslatePG_NotNullViolation(t *testing.T) {
	t.Parallel()
	got := errs.TranslatePG(pgErr(pgerrcode.NotNullViolation))
	if !errors.Is(got, errs.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", got)
	}
}

func TestTranslatePG_UniqueConstraint(t *testing.T) {
	t.Parallel()
	got := errs.TranslatePG(pgErr(pgerrcode.UniqueViolation))
	if !errors.Is(got, errs.ErrConstraintViolation) {
		t.Fatalf("expected ErrConstraintViolation, got %v", got)
	}
}

func TestTranslatePG_UnknownErrorPassthrough(t *testing.T) {
	t.Parallel()
	sentinel := errors.New("some unknown db error")
	got := errs.TranslatePG(sentinel)
	if !errors.Is(got, sentinel) {
		t.Fatalf("expected original error passthrough, got %v", got)
	}
}
