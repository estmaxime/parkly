package postgres_test

import (
	"testing"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func pgErr(code string) *pgconn.PgError { return &pgconn.PgError{Code: code} }

func TestUniqueConstraintViolation(t *testing.T) {
	t.Parallel()
	if !UniqueConstraintViolation(pgErr(pgerrcode.UniqueViolation)) {
		t.Fatal("expected true for unique violation")
	}
	if UniqueConstraintViolation(pgErr(pgerrcode.ForeignKeyViolation)) {
		t.Fatal("expected false for non-unique error")
	}
	if UniqueConstraintViolation(nil) {
		t.Fatal("expected false for nil")
	}
}

func TestExclusionViolation(t *testing.T) {
	t.Parallel()
	if !ExclusionViolation(pgErr(pgerrcode.ExclusionViolation)) {
		t.Fatal("expected true")
	}
	if ExclusionViolation(pgErr(pgerrcode.UniqueViolation)) {
		t.Fatal("expected false")
	}
}

func TestForeignKeyViolation(t *testing.T) {
	t.Parallel()
	if !ForeignKeyViolation(pgErr(pgerrcode.ForeignKeyViolation)) {
		t.Fatal("expected true")
	}
	if ForeignKeyViolation(pgErr(pgerrcode.UniqueViolation)) {
		t.Fatal("expected false")
	}
}

func TestCheckViolation(t *testing.T) {
	t.Parallel()
	if !CheckViolation(pgErr(pgerrcode.CheckViolation)) {
		t.Fatal("expected true")
	}
	if CheckViolation(pgErr(pgerrcode.UniqueViolation)) {
		t.Fatal("expected false")
	}
}

func TestNotNullViolation(t *testing.T) {
	t.Parallel()
	if !NotNullViolation(pgErr(pgerrcode.NotNullViolation)) {
		t.Fatal("expected true")
	}
	if NotNullViolation(pgErr(pgerrcode.UniqueViolation)) {
		t.Fatal("expected false")
	}
}

func TestNoRowsFound(t *testing.T) {
	t.Parallel()
	if !NoRowsFound(pgx.ErrNoRows) {
		t.Fatal("expected true for pgx.ErrNoRows")
	}
	if NoRowsFound(pgErr(pgerrcode.UniqueViolation)) {
		t.Fatal("expected false for pgErr")
	}
	if NoRowsFound(nil) {
		t.Fatal("expected false for nil")
	}
}
