package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	sq "github.com/Masterminds/squirrel"

	"github.com/estmaxime/parkly/services/notification/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/notification/internal/domain/entity"
)

// PushTokenRepository stores push_tokens in Postgres.
type PushTokenRepository struct {
	db *postgres.DB
}

// NewPushTokenRepository returns a PushTokenRepository on db.
func NewPushTokenRepository(db *postgres.DB) *PushTokenRepository {
	return &PushTokenRepository{db: db}
}

// Upsert registers the token for the user's device. A device that is already
// registered gets the new token; a token registered to another device moves
// to this one, since a token belongs to one device.
func (r *PushTokenRepository) Upsert(ctx context.Context, token *aggregate.PushToken) error {
	const op = "postgres.(PushTokenRepository).Upsert"

	err := r.db.InTx(ctx, postgres.ReadCommitted, func(tx pgx.Tx) error {
		exists, err := r.deviceExists(ctx, tx, token)
		if err != nil {
			return err
		}

		if !exists {
			return r.insertToken(ctx, tx, token)
		}

		if err := r.deleteOldTokenOwner(ctx, tx, token); err != nil {
			return err
		}

		return r.updateTargetToken(ctx, tx, token)
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// Disable stops pushes to every token of the user's device.
func (r *PushTokenRepository) Disable(ctx context.Context, userID uuid.UUID, deviceID string) error {
	const op = "postgres.(PushTokenRepository).Disable"

	query, args, err := r.db.Builder.
		Update(pushTokenTable).
		Set(enabledColumn, false).
		Set(updatedAtColumn, time.Now()).
		Where(sq.Eq{
			userIDColumn:   userID,
			deviceIDColumn: deviceID,
		}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		if translated := postgres.TranslatePostgresErr(err); !errors.Is(translated, err) {
			return translated
		}

		return fmt.Errorf("%s: execute: %w", op, err)
	}

	return nil
}

// DeleteByUser deletes every device of the user.
func (r *PushTokenRepository) DeleteByUser(ctx context.Context, userID uuid.UUID) error {
	const op = "postgres.(PushTokenRepository).DeleteByUser"

	query, args, err := r.db.Builder.Delete(pushTokenTable).Where(sq.Eq{userIDColumn: userID}).ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: execute: %w", op, err)
	}

	return nil
}

// ListEnabledByUser returns the user's enabled devices for provider.
func (r *PushTokenRepository) ListEnabledByUser(
	ctx context.Context,
	userID uuid.UUID,
	provider string,
) ([]*aggregate.PushToken, error) {
	const op = "postgres.(PushTokenRepository).ListEnabledByUser"

	query, args, err := r.db.Builder.
		Select(
			idColumn,
			userIDColumn,
			deviceIDColumn,
			tokenColumn,
			providerColumn,
			platformColumn,
			appVersionColumn,
			enabledColumn,
			lastSeenAtColumn,
			lastSuccessAtColumn,
			lastFailureAtColumn,
			failureCountColumn,
			createdAtColumn,
			updatedAtColumn,
		).
		From(pushTokenTable).
		Where(sq.Eq{userIDColumn: userID, providerColumn: provider, enabledColumn: true}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: query: %w", op, err)
	}
	defer rows.Close()

	out := make([]*aggregate.PushToken, 0)

	for rows.Next() {
		var (
			pushToken     aggregate.PushToken
			scannedUserID uuid.UUID
		)

		if err = rows.Scan(
			&pushToken.ID,
			&scannedUserID,
			&pushToken.DeviceID,
			&pushToken.Token,
			&pushToken.Provider,
			&pushToken.Platform,
			&pushToken.AppVersion,
			&pushToken.Enabled,
			&pushToken.LastSeenAt,
			&pushToken.LastSuccessAt,
			&pushToken.LastFailureAt,
			&pushToken.FailureCount,
			&pushToken.CreatedAt,
			&pushToken.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("%s: scan: %w", op, err)
		}

		pushToken.UserID = entity.UserID(scannedUserID)
		out = append(out, &pushToken)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate: %w", op, err)
	}

	return out, nil
}

// MarkSuccesses records a delivered push for each token and resets its failure count.
func (r *PushTokenRepository) MarkSuccesses(ctx context.Context, ids []uuid.UUID) error {
	const op = "postgres.(PushTokenRepository).MarkSuccesses"

	if len(ids) == 0 {
		return nil
	}

	now := time.Now()

	query, args, err := r.db.Builder.
		Update(pushTokenTable).
		Set(lastSuccessAtColumn, now).
		Set(failureCountColumn, 0).
		Set(updatedAtColumn, now).
		Where(sq.Eq{idColumn: ids}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		if translated := postgres.TranslatePostgresErr(err); !errors.Is(translated, err) {
			return translated
		}

		return fmt.Errorf("%s: execute: %w", op, err)
	}

	return nil
}

// MarkFailures records a failed push for each token, and disables the tokens when disable is set.
func (r *PushTokenRepository) MarkFailures(ctx context.Context, ids []uuid.UUID, disable bool) error {
	const op = "postgres.(PushTokenRepository).MarkFailures"

	if len(ids) == 0 {
		return nil
	}

	now := time.Now()

	builder := r.db.Builder.
		Update(pushTokenTable).
		Set(lastFailureAtColumn, now).
		Set(failureCountColumn, sq.Expr(failureCountColumn+" + 1")).
		Set(updatedAtColumn, now).
		Where(sq.Eq{idColumn: ids})
	if disable {
		builder = builder.Set(enabledColumn, false)
	}

	query, args, err := builder.ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		if translated := postgres.TranslatePostgresErr(err); !errors.Is(translated, err) {
			return translated
		}

		return fmt.Errorf("%s: execute: %w", op, err)
	}

	return nil
}

func (r *PushTokenRepository) deviceExists(ctx context.Context, tx pgx.Tx, token *aggregate.PushToken) (bool, error) {
	const op = "postgres.(PushTokenRepository).deviceExists"

	query, args, err := r.db.Builder.
		Select(idColumn).
		From(pushTokenTable).
		Where(sq.Eq{
			userIDColumn:   token.UserID.UUID(),
			deviceIDColumn: token.DeviceID,
			providerColumn: token.Provider,
		}).
		ToSql()
	if err != nil {
		return false, fmt.Errorf("%s: build query: %w", op, err)
	}

	var id uuid.UUID

	err = tx.QueryRow(ctx, query, args...).Scan(&id)

	switch {
	case err == nil:
		return true, nil
	case postgres.NoRowsFound(err):
		return false, nil
	default:
		return false, fmt.Errorf("%s: execute: %w", op, err)
	}
}

func (r *PushTokenRepository) insertToken(ctx context.Context, tx pgx.Tx, token *aggregate.PushToken) error {
	const op = "postgres.(PushTokenRepository).insertToken"

	var appVersion any
	if token.AppVersion != nil {
		appVersion = *token.AppVersion
	}

	query, args, err := r.db.Builder.
		Insert(pushTokenTable).
		Columns(
			idColumn,
			userIDColumn,
			deviceIDColumn,
			tokenColumn,
			providerColumn,
			platformColumn,
			appVersionColumn,
			enabledColumn,
			lastSeenAtColumn,
			createdAtColumn,
			updatedAtColumn,
		).
		Values(
			token.ID,
			token.UserID.UUID(),
			token.DeviceID,
			token.Token,
			token.Provider,
			token.Platform,
			appVersion,
			true,
			token.LastSeenAt,
			token.CreatedAt,
			token.UpdatedAt,
		).
		Suffix(`ON CONFLICT (provider, token) DO UPDATE SET
			user_id = EXCLUDED.user_id,
			device_id = EXCLUDED.device_id,
			platform = EXCLUDED.platform,
			app_version = EXCLUDED.app_version,
			enabled = TRUE,
			last_seen_at = EXCLUDED.last_seen_at,
			failure_count = 0,
			updated_at = EXCLUDED.updated_at`).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	if _, err = tx.Exec(ctx, query, args...); err != nil {
		if translated := postgres.TranslatePostgresErr(err); !errors.Is(translated, err) {
			return translated
		}

		return fmt.Errorf("%s: execute: %w", op, err)
	}

	return nil
}

func (r *PushTokenRepository) deleteOldTokenOwner(ctx context.Context, tx pgx.Tx, token *aggregate.PushToken) error {
	const op = "postgres.(PushTokenRepository).deleteOldTokenOwner"

	query, args, err := r.db.Builder.
		Delete(pushTokenTable).
		Where(sq.And{
			sq.Eq{providerColumn: token.Provider, tokenColumn: token.Token},
			sq.Expr("NOT ("+userIDColumn+" = ? AND "+deviceIDColumn+" = ?)", token.UserID.UUID(), token.DeviceID),
		}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	if _, err = tx.Exec(ctx, query, args...); err != nil {
		if translated := postgres.TranslatePostgresErr(err); !errors.Is(translated, err) {
			return translated
		}

		return fmt.Errorf("%s: execute: %w", op, err)
	}

	return nil
}

func (r *PushTokenRepository) updateTargetToken(ctx context.Context, tx pgx.Tx, token *aggregate.PushToken) error {
	const op = "postgres.(PushTokenRepository).updateTargetToken"

	var appVersion any
	if token.AppVersion != nil {
		appVersion = *token.AppVersion
	}

	query, args, err := r.db.Builder.
		Update(pushTokenTable).
		Set(tokenColumn, token.Token).
		Set(platformColumn, token.Platform).
		Set(appVersionColumn, appVersion).
		Set(enabledColumn, true).
		Set(lastSeenAtColumn, token.LastSeenAt).
		Set(failureCountColumn, 0).
		Set(updatedAtColumn, token.UpdatedAt).
		Where(sq.Eq{
			userIDColumn:   token.UserID.UUID(),
			deviceIDColumn: token.DeviceID,
			providerColumn: token.Provider,
		}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	if _, err = tx.Exec(ctx, query, args...); err != nil {
		if translated := postgres.TranslatePostgresErr(err); !errors.Is(translated, err) {
			return translated
		}

		return fmt.Errorf("%s: execute: %w", op, err)
	}

	return nil
}
