package postgres

import (
	"context"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type PushTokenRepository struct {
	db *postgres.DB
}

func NewPushTokenRepository(db *postgres.DB) *PushTokenRepository {
	return &PushTokenRepository{db: db}
}

func (r *PushTokenRepository) Upsert(ctx context.Context, token *aggregate.PushToken) error {
	const op = "postgres.(PushTokenRepository).Upsert"

	var appVersion any
	if token.AppVersion != nil {
		appVersion = *token.AppVersion
	}

	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%s: begin tx: %w", op, err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	targetQuery, targetArgs, err := r.db.Builder.
		Select(idColumn).
		From(pushTokenTable).
		Where(sq.Eq{
			userIDColumn:   token.UserID.UUID(),
			deviceIDColumn: token.DeviceID,
			providerColumn: token.Provider,
		}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build target lookup: %w", op, err)
	}

	var targetID uuid.UUID
	targetExists := true
	if err = tx.QueryRow(ctx, targetQuery, targetArgs...).Scan(&targetID); err != nil {
		if postgres.NoRowsFound(err) {
			targetExists = false
		} else {
			return fmt.Errorf("%s: lookup target token: %w", op, err)
		}
	}

	if targetExists {
		if err = r.deleteOldTokenOwner(ctx, tx, token); err != nil {
			return err
		}
		if err = r.updateTargetToken(ctx, tx, token); err != nil {
			return err
		}
		if err = tx.Commit(ctx); err != nil {
			return fmt.Errorf("%s: commit: %w", op, err)
		}
		return nil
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
		return fmt.Errorf("%s: build upsert: %w", op, err)
	}

	if _, err = tx.Exec(ctx, query, args...); err != nil {
		if translated := repoerrs.TranslatePG(err); translated != err {
			return translated
		}
		return fmt.Errorf("%s: execute upsert: %w", op, err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: commit: %w", op, err)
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
		if translated := repoerrs.TranslatePG(err); translated != err {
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
		if translated := repoerrs.TranslatePG(err); translated != err {
			return translated
		}
		return fmt.Errorf("%s: execute: %w", op, err)
	}
	return nil
}

func (r *PushTokenRepository) Disable(ctx context.Context, userID uuid.UUID, deviceID, token, provider string) error {
	const op = "postgres.(PushTokenRepository).Disable"

	query, args, err := r.db.Builder.
		Update(pushTokenTable).
		Set(enabledColumn, false).
		Set(updatedAtColumn, time.Now()).
		Where(sq.Eq{
			userIDColumn:   userID,
			deviceIDColumn: deviceID,
			tokenColumn:    token,
			providerColumn: provider,
		}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		if translated := repoerrs.TranslatePG(err); translated != err {
			return translated
		}
		return fmt.Errorf("%s: execute: %w", op, err)
	}
	return nil
}

func (r *PushTokenRepository) ListEnabledByUser(ctx context.Context, userID uuid.UUID, provider string) ([]*aggregate.PushToken, error) {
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
		var pushToken aggregate.PushToken
		var scannedUserID uuid.UUID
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
		if translated := repoerrs.TranslatePG(err); translated != err {
			return translated
		}
		return fmt.Errorf("%s: execute: %w", op, err)
	}
	return nil
}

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
		if translated := repoerrs.TranslatePG(err); translated != err {
			return translated
		}
		return fmt.Errorf("%s: execute: %w", op, err)
	}
	return nil
}
