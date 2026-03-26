package postgres

import (
	"context"
	"fmt"
	sq "github.com/Masterminds/squirrel"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"time"

	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
)

// TODO: hash token in service

type RefreshTokenRepository struct {
	db *postgres.DB
}

func NewRefreshTokenRepository(db *postgres.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, userID uuid.UUID, hashedToken string, expiresAt time.Time) error {
	const op = "postgres.(RefreshTokenRepository).Create"

	query, args, err := r.db.Builder.Insert(refreshTokenTable).
		Columns(userIDColumn, tokenHashColumn, expiresAtColumn).
		Values(userID, hashedToken, expiresAt).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *RefreshTokenRepository) GetUserByToken(ctx context.Context, hashedToken string) (uuid.UUID, error) {
	const op = "postgres.(RefreshTokenRepository).GetUserByToken"

	var where sq.And
	where = append(where, sq.Eq{tokenHashColumn: hashedToken}, sq.Eq{"revoked": false}, sq.Gt{expiresAtColumn: time.Now()})
	query, args, err := r.db.Builder.Select(userIDColumn).
		From(refreshTokenTable).
		Where(where).
		ToSql()
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s: %w", op, err)
	}

	var userID uuid.UUID
	if err = r.db.QueryRow(ctx, query, args...).Scan(&userID); err != nil {
		if postgres.NoRowsFound(err) {
			return uuid.Nil, errs.ErrUserNotFoundByRefreshToken
		}
		return uuid.Nil, fmt.Errorf("%s: failed to execute select query: %w", op, err)
	}

	return userID, nil
}

func (r *RefreshTokenRepository) Revoke(ctx context.Context, hashedToken string) error {
	const op = "postgres.(RefreshTokenRepository).Revoke"
	query, args, err := r.db.Builder.Update(refreshTokenTable).
		Set(revokedColumn, true).
		Where(sq.Eq{tokenHashColumn: hashedToken}).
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

func (r *RefreshTokenRepository) RevokeAllForUser(ctx context.Context, userID uuid.UUID) error {
	const op = "postgres.(RefreshTokenRepository).RevokeAllForUser"
	query, args, err := r.db.Builder.Update(refreshTokenTable).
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
