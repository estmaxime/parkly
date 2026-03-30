package postgres

import (
	"context"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
)

type RefreshTokenRepository struct {
	db *postgres.DB
}

func NewRefreshTokenRepository(db *postgres.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, userID uuid.UUID, hashedToken string, deviceID string, expiresAt time.Time) error {
	const op = "postgres.(RefreshTokenRepository).Create"

	query, args, err := r.db.Builder.Insert(sessionTable).
		Columns(userIDColumn, tokenHashColumn, deviceIDColumn, expiresAtColumn).
		Values(userID, hashedToken, deviceID, expiresAt).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *RefreshTokenRepository) GetActiveSessionsByDeviceID(ctx context.Context, deviceID string) ([]entities.Session, error) {
	const op = "postgres.(RefreshTokenRepository).GetActiveSessionsByDeviceID"

	query, args, err := r.db.Builder.
		Select(idColumn, userIDColumn, deviceIDColumn, tokenHashColumn).
		From(sessionTable).
		Where(sq.And{sq.Eq{deviceIDColumn: deviceID, revokedColumn: false}, sq.Gt{expiresAtColumn: time.Now()}}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	sessions := make([]entities.Session, 0, 4)
	for rows.Next() {
		var session entities.Session
		if err = rows.Scan(&session.ID, &session.UserID, &session.DeviceID, &session.TokenHash); err != nil {
			return nil, fmt.Errorf("%s: scan active session: %w", op, err)
		}
		sessions = append(sessions, session)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: rows iteration: %w", op, err)
	}

	return sessions, nil
}

func (r *RefreshTokenRepository) RevokeByID(ctx context.Context, id uuid.UUID) error {
	const op = "postgres.(RefreshTokenRepository).RevokeByID"
	query, args, err := r.db.Builder.Update(sessionTable).
		Set(revokedColumn, true).
		Where(sq.Eq{idColumn: id}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: failed to build update query: %w", op, err)
	}

	tag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: failed to execute update query: %w", op, err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrUserNotFoundByRefreshToken
	}
	return nil
}

func (r *RefreshTokenRepository) RevokeByUserDevice(ctx context.Context, userID uuid.UUID, deviceID string) error {
	const op = "postgres.(RefreshTokenRepository).RevokeByUserDevice"
	query, args, err := r.db.Builder.Update(sessionTable).
		Set(revokedColumn, true).
		Where(sq.Eq{userIDColumn: userID, deviceIDColumn: deviceID, revokedColumn: false}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: failed to build update query: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: failed to execute update query: %w", op, err)
	}
	return nil
}

func (r *RefreshTokenRepository) RevokeAllForUser(ctx context.Context, userID uuid.UUID) error {
	const op = "postgres.(RefreshTokenRepository).RevokeAllForUser"
	query, args, err := r.db.Builder.Update(sessionTable).
		Set(revokedColumn, true).
		Where(sq.Eq{userIDColumn: userID, revokedColumn: false}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: failed to build update query: %w", op, err)
	}

	tag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: failed to execute update query: %w", op, err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrUserNotFoundByRefreshToken
	}
	return nil
}
