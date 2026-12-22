package postgres_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"
)

func pgErr(code string) *pgconn.PgError { return &pgconn.PgError{Code: code} }

func TestTranslatePostgresErr(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		code string
		want error
	}{
		{code: pgerrcode.UniqueViolation, want: postgres.ErrConstraintViolation},
		{code: pgerrcode.ExclusionViolation, want: postgres.ErrConstraintViolation},
		{code: pgerrcode.ForeignKeyViolation, want: postgres.ErrForeignKeyMissing},
		{code: pgerrcode.CheckViolation, want: postgres.ErrInvalidInput},
		{code: pgerrcode.NotNullViolation, want: postgres.ErrInvalidInput},
		{code: pgerrcode.DeadlockDetected, want: postgres.ErrDeadlockDetected},
	}

	for _, tc := range testCases {
		t.Run(tc.code, func(t *testing.T) {
			t.Parallel()

			if got := postgres.TranslatePostgresErr(pgErr(tc.code)); !errors.Is(got, tc.want) {
				t.Fatalf("TranslatePostgresErr(%s) = %v, want %v", tc.code, got, tc.want)
			}

			// A wrapped Postgres error is found too.
			if got := postgres.TranslatePostgresErr(fmt.Errorf("insert: %w", pgErr(tc.code))); !errors.Is(got, tc.want) {
				t.Fatalf("TranslatePostgresErr(wrapped %s) = %v, want %v", tc.code, got, tc.want)
			}
		})
	}
}

func TestTranslatePostgresErr_NilReturnsNil(t *testing.T) {
	t.Parallel()

	if got := postgres.TranslatePostgresErr(nil); got != nil {
		t.Fatalf("TranslatePostgresErr(nil) = %v, want nil", got)
	}
}

func TestTranslatePostgresErr_OtherErrorsPassThrough(t *testing.T) {
	t.Parallel()

	for _, original := range []error{errors.New("connection reset"), pgErr(pgerrcode.SerializationFailure)} {
		if got := postgres.TranslatePostgresErr(original); !errors.Is(got, original) {
			t.Fatalf("TranslatePostgresErr(%v) = %v, want the error itself", original, got)
		}
	}
}

func TestUniqueConstraintViolation(t *testing.T) {
	t.Parallel()

	if !postgres.UniqueConstraintViolation(pgErr(pgerrcode.UniqueViolation)) {
		t.Fatal("expected true for unique violation")
	}

	if postgres.UniqueConstraintViolation(pgErr(pgerrcode.ForeignKeyViolation)) {
		t.Fatal("expected false for non-unique error")
	}

	if postgres.UniqueConstraintViolation(nil) {
		t.Fatal("expected false for nil")
	}
}

func TestExclusionViolation(t *testing.T) {
	t.Parallel()

	if !postgres.ExclusionViolation(pgErr(pgerrcode.ExclusionViolation)) {
		t.Fatal("expected true")
	}

	if postgres.ExclusionViolation(pgErr(pgerrcode.UniqueViolation)) {
		t.Fatal("expected false")
	}
}

func TestForeignKeyViolation(t *testing.T) {
	t.Parallel()

	if !postgres.ForeignKeyViolation(pgErr(pgerrcode.ForeignKeyViolation)) {
		t.Fatal("expected true")
	}

	if postgres.ForeignKeyViolation(pgErr(pgerrcode.UniqueViolation)) {
		t.Fatal("expected false")
	}
}

func TestCheckViolation(t *testing.T) {
	t.Parallel()

	if !postgres.CheckViolation(pgErr(pgerrcode.CheckViolation)) {
		t.Fatal("expected true")
	}

	if postgres.CheckViolation(pgErr(pgerrcode.UniqueViolation)) {
		t.Fatal("expected false")
	}
}

func TestNotNullViolation(t *testing.T) {
	t.Parallel()

	if !postgres.NotNullViolation(pgErr(pgerrcode.NotNullViolation)) {
		t.Fatal("expected true")
	}

	if postgres.NotNullViolation(pgErr(pgerrcode.UniqueViolation)) {
		t.Fatal("expected false")
	}
}

func TestNoRowsFound(t *testing.T) {
	t.Parallel()

	if !postgres.NoRowsFound(pgx.ErrNoRows) {
		t.Fatal("expected true for pgx.ErrNoRows")
	}

	if postgres.NoRowsFound(pgErr(pgerrcode.UniqueViolation)) {
		t.Fatal("expected false for pgErr")
	}

	if postgres.NoRowsFound(nil) {
		t.Fatal("expected false for nil")
	}
}

func TestDeadlockDetected(t *testing.T) {
	t.Parallel()

	if !postgres.DeadlockDetected(pgErr(pgerrcode.DeadlockDetected)) {
		t.Fatal("expected true")
	}

	if postgres.DeadlockDetected(pgErr(pgerrcode.SerializationFailure)) {
		t.Fatal("expected false")
	}
}
