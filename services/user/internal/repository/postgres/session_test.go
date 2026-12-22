package postgres_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v3"

	"github.com/estmaxime/parkly/services/user/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/user/internal/repository/errs"
	"github.com/estmaxime/parkly/services/user/internal/repository/postgres"
)

const (
	revokeDeviceSessions = `UPDATE sessions SET revoked = \$1 WHERE device_id = \$2 AND revoked = \$3 AND user_id = \$4`
	insertSession        = `INSERT INTO sessions \(id,user_id,device_id,token_hash,expires_at\) VALUES`
	revokeActiveSession  = `UPDATE sessions SET revoked = \$1 WHERE id = \$2 AND revoked = \$3 AND expires_at > now\(\)`
)

func TestSessionRepository_Create(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	session := entity.NewSession(uuid.New(), "device-1", "hash", time.Now().Add(time.Hour))

	mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	mock.ExpectExec(revokeDeviceSessions).
		WithArgs(true, "device-1", false, session.UserID.String()).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	mock.ExpectExec(insertSession).
		WithArgs(session.ID, session.UserID, "device-1", "hash", session.ExpiresAt).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	mock.ExpectCommit()

	if err := postgres.NewSessionRepository(db).Create(t.Context(), session); err != nil {
		t.Fatalf("Create: %v", err)
	}
}

func TestSessionRepository_FindActive(t *testing.T) {
	t.Parallel()

	t.Run("found", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		id, userID, expiresAt := uuid.New(), uuid.New(), time.Now().Add(time.Hour)

		mock.ExpectQuery(`SELECT id, user_id, device_id, token_hash, expires_at FROM sessions `+
			`WHERE device_id = \$1 AND revoked = \$2 AND token_hash = \$3 AND expires_at > now\(\)`).
			WithArgs("device-1", false, "hash").
			WillReturnRows(pgxmock.NewRows([]string{"id", "user_id", "device_id", "token_hash", "expires_at"}).
				AddRow(id, userID, "device-1", "hash", expiresAt))

		session, err := postgres.NewSessionRepository(db).FindActive(t.Context(), "hash", "device-1")
		if err != nil || session.ID != id || session.UserID != userID {
			t.Fatalf("FindActive: %+v, %v", session, err)
		}
	})

	t.Run("unknown token", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		mock.ExpectQuery("SELECT .* FROM sessions").WithArgs(anyArgs(3)...).WillReturnError(pgx.ErrNoRows)

		if _, err := postgres.NewSessionRepository(db).FindActive(t.Context(), "hash", "device-1"); !errors.Is(err,
			repoerrs.ErrSessionNotFound) {
			t.Fatalf("expected ErrSessionNotFound, got %v", err)
		}
	})
}

func TestSessionRepository_Rotate(t *testing.T) {
	t.Parallel()

	t.Run("replaces the old session", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		oldID := uuid.New()
		next := entity.NewSession(uuid.New(), "device-1", "new-hash", time.Now().Add(time.Hour))

		mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
		mock.ExpectExec(revokeActiveSession).WithArgs(true, oldID.String(), false).WillReturnResult(pgxmock.NewResult("UPDATE", 1))
		mock.ExpectExec(revokeDeviceSessions).WithArgs(anyArgs(4)...).WillReturnResult(pgxmock.NewResult("UPDATE", 0))
		mock.ExpectExec(insertSession).WithArgs(anyArgs(5)...).WillReturnResult(pgxmock.NewResult("INSERT", 1))
		mock.ExpectCommit()

		if err := postgres.NewSessionRepository(db).Rotate(t.Context(), oldID, next); err != nil {
			t.Fatalf("Rotate: %v", err)
		}
	})

	t.Run("a session already rotated is not reused", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)

		mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
		mock.ExpectExec(revokeActiveSession).WithArgs(anyArgs(3)...).WillReturnResult(pgxmock.NewResult("UPDATE", 0))
		mock.ExpectRollback()

		next := entity.NewSession(uuid.New(), "device-1", "new-hash", time.Now().Add(time.Hour))
		if err := postgres.NewSessionRepository(db).Rotate(t.Context(), uuid.New(), next); !errors.Is(err,
			repoerrs.ErrSessionNotFound) {
			t.Fatalf("expected ErrSessionNotFound, got %v", err)
		}
	})
}

func TestSessionRepository_Revoke(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	repo := postgres.NewSessionRepository(db)
	id := uuid.New()

	mock.ExpectExec(revokeActiveSession).WithArgs(true, id.String(), false).WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	mock.ExpectExec(revokeActiveSession).WithArgs(true, id.String(), false).WillReturnResult(pgxmock.NewResult("UPDATE", 0))

	if err := repo.Revoke(t.Context(), id); err != nil {
		t.Fatalf("Revoke: %v", err)
	}

	if err := repo.Revoke(t.Context(), id); !errors.Is(err, repoerrs.ErrSessionNotFound) {
		t.Fatalf("second Revoke: got %v, want ErrSessionNotFound", err)
	}
}
