package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	sq "github.com/Masterminds/squirrel"

	"github.com/estmaxime/parkly/services/user/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/user/internal/repository/errs"
	"github.com/estmaxime/parkly/services/user/internal/service"
)

// SessionRepository stores refresh-token sessions in Postgres. Revoked and
// expired sessions keep their rows.
type SessionRepository struct {
	db *postgres.DB
}

var _ service.SessionRepository = (*SessionRepository)(nil)

// NewSessionRepository returns a SessionRepository on db.
func NewSessionRepository(db *postgres.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

// Create revokes the user's active sessions on the session's device and
// stores the new one, in one transaction.
func (r *SessionRepository) Create(ctx context.Context, session *entity.Session) error {
	const op = "postgres.(SessionRepository).Create"

	if err := r.db.InTx(ctx, postgres.ReadCommitted, func(tx pgx.Tx) error { return r.replace(ctx, tx, session) }); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// FindActive returns the unrevoked, unexpired session with the token hash on
// the device, or ErrSessionNotFound.
func (r *SessionRepository) FindActive(ctx context.Context, tokenHash, deviceID string) (*entity.Session, error) {
	const op = "postgres.(SessionRepository).FindActive"

	query, args, err := r.db.Builder.
		Select(sessionColumns()...).
		From(sessionTable).
		Where(sq.Eq{tokenHashColumn: tokenHash, deviceIDColumn: deviceID, revokedColumn: false}).
		Where(notExpired).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var session entity.Session

	err = r.db.QueryRow(ctx, query, args...).
		Scan(&session.ID, &session.UserID, &session.DeviceID, &session.TokenHash, &session.ExpiresAt)
	if err != nil {
		if postgres.NoRowsFound(err) {
			return nil, repoerrs.ErrSessionNotFound
		}

		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &session, nil
}

// Rotate revokes the session oldID, which must still be active, and stores
// next in its place, in one transaction. When two requests rotate the same
// session, the second gets ErrSessionNotFound.
func (r *SessionRepository) Rotate(ctx context.Context, oldID uuid.UUID, next *entity.Session) error {
	const op = "postgres.(SessionRepository).Rotate"

	err := r.db.InTx(ctx, postgres.ReadCommitted, func(tx pgx.Tx) error {
		if err := r.revokeActive(ctx, tx, oldID); err != nil {
			return err
		}

		return r.replace(ctx, tx, next)
	})
	if err != nil {
		if errors.Is(err, repoerrs.ErrSessionNotFound) {
			return err
		}

		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// Revoke revokes the active session id, or returns ErrSessionNotFound.
func (r *SessionRepository) Revoke(ctx context.Context, id uuid.UUID) error {
	const op = "postgres.(SessionRepository).Revoke"

	err := r.revokeActive(ctx, r.db.Pool, id)
	if err != nil && !errors.Is(err, repoerrs.ErrSessionNotFound) {
		return fmt.Errorf("%s: %w", op, err)
	}

	return err
}

// execer runs statements: the pool or a transaction.
type execer interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

// replace revokes the user's active sessions on next's device and inserts next.
func (r *SessionRepository) replace(ctx context.Context, tx pgx.Tx, next *entity.Session) error {
	query, args, err := r.db.Builder.
		Update(sessionTable).
		Set(revokedColumn, true).
		Where(sq.Eq{userIDColumn: next.UserID, deviceIDColumn: next.DeviceID, revokedColumn: false}).
		ToSql()
	if err != nil {
		return fmt.Errorf("build revoke device sessions: %w", err)
	}

	if _, err = tx.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("revoke device sessions: %w", err)
	}

	query, args, err = r.db.Builder.
		Insert(sessionTable).
		Columns(sessionColumns()...).
		Values(next.ID, next.UserID, next.DeviceID, next.TokenHash, next.ExpiresAt).
		ToSql()
	if err != nil {
		return fmt.Errorf("build insert session: %w", err)
	}

	if _, err = tx.Exec(ctx, query, args...); err != nil {
		return translate("insert session", err)
	}

	return nil
}

// revokeActive revokes session id if it is still active, or returns ErrSessionNotFound.
func (r *SessionRepository) revokeActive(ctx context.Context, db execer, id uuid.UUID) error {
	query, args, err := r.db.Builder.
		Update(sessionTable).
		Set(revokedColumn, true).
		Where(sq.Eq{idColumn: id, revokedColumn: false}).
		Where(notExpired).
		ToSql()
	if err != nil {
		return fmt.Errorf("build revoke session: %w", err)
	}

	tag, err := db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return repoerrs.ErrSessionNotFound
	}

	return nil
}
