package postgres_test

import (
	"testing"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/estmaxime/parkly/pkg/storage/postgres"
)

func pgErr(code string) *pgconn.PgError { return &pgconn.PgError{Code: code} }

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

func TestDeadlockDetected(t *testing.T) {
	t.Parallel()

	if !postgres.DeadlockDetected(pgErr(pgerrcode.DeadlockDetected)) {
		t.Fatal("expected true")
	}

	if postgres.DeadlockDetected(pgErr(pgerrcode.SerializationFailure)) {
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
