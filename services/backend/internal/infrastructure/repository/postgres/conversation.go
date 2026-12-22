package postgres

import (
	"bytes"
	"context"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/estmaxime/parkly/internal/domain/aggregate"
	repoerrs "github.com/estmaxime/parkly/internal/infrastructure/repository/errs"
	repodto "github.com/estmaxime/parkly/internal/infrastructure/repository/postgres/dto"
	"github.com/estmaxime/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
)

type ConversationRepository struct {
	db *postgres.DB
}

func NewConversationRepository(db *postgres.DB) *ConversationRepository {
	return &ConversationRepository{db: db}
}

// GetOrCreate returns an existing conversation between two users, creating it if it doesn't exist.
func (r *ConversationRepository) GetOrCreate(ctx context.Context, userAID, userBID uuid.UUID) (*aggregate.Conversation, error) {
	const op = "postgres.(ConversationRepository).GetOrCreate"

	user1ID, user2ID := orderedUUIDs(userAID, userBID)
	now := time.Now()

	query, args, err := r.db.Builder.
		Insert(conversationTable).
		Columns(idColumn, user1IDColumn, user2IDColumn, createdAtColumn, updatedAtColumn).
		Values(uuid.Must(uuid.NewV7()), user1ID, user2ID, now, now).
		Suffix("ON CONFLICT (user1_id, user2_id) DO UPDATE SET deleted_at_user1 = NULL, deleted_at_user2 = NULL, updated_at = EXCLUDED.updated_at RETURNING id, user1_id, user2_id, created_at, updated_at").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var d repodto.ConversationDTO
	if err = r.db.QueryRow(ctx, query, args...).Scan(d.ScanDest()...); err != nil {
		if postgres.NoRowsFound(err) {
			return r.getByUsers(ctx, op, user1ID, user2ID)
		}
		return nil, fmt.Errorf("%s: execute: %w", op, err)
	}
	return d.ToAggregate(), nil
}

func (r *ConversationRepository) GetByID(ctx context.Context, id uuid.UUID) (*aggregate.Conversation, error) {
	const op = "postgres.(ConversationRepository).GetByID"

	query, args, err := r.db.Builder.
		Select("id", "user1_id", "user2_id", "created_at", "updated_at").
		From(conversationTable).
		Where(sq.Eq{idColumn: id}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var d repodto.ConversationDTO
	if err = r.db.QueryRow(ctx, query, args...).Scan(d.ScanDest()...); err != nil {
		if postgres.NoRowsFound(err) {
			return nil, repoerrs.ErrConversationNotFound
		}
		return nil, fmt.Errorf("%s: execute: %w", op, err)
	}
	return d.ToAggregate(), nil
}

// GetByIDForUser returns a conversation only if the user participates and has not soft-deleted it.
func (r *ConversationRepository) GetByIDForUser(ctx context.Context, convID, userID uuid.UUID) (*aggregate.Conversation, error) {
	const op = "postgres.(ConversationRepository).GetByIDForUser"

	query, args, err := r.db.Builder.
		Select("id", "user1_id", "user2_id", "created_at", "updated_at").
		From(conversationTable).
		Where(sq.And{
			sq.Eq{idColumn: convID},
			sq.Or{
				sq.And{sq.Eq{user1IDColumn: userID}, sq.Expr(deletedAtUser1Column + " IS NULL")},
				sq.And{sq.Eq{user2IDColumn: userID}, sq.Expr(deletedAtUser2Column + " IS NULL")},
			},
		}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var d repodto.ConversationDTO
	if err = r.db.QueryRow(ctx, query, args...).Scan(d.ScanDest()...); err != nil {
		if postgres.NoRowsFound(err) {
			return nil, repoerrs.ErrConversationNotFound
		}
		return nil, fmt.Errorf("%s: execute: %w", op, err)
	}
	return d.ToAggregate(), nil
}

// GetByUserID returns all conversations visible for a user ordered by most recently updated.
func (r *ConversationRepository) GetByUserID(ctx context.Context, userID uuid.UUID, limit, offset uint64) ([]*aggregate.Conversation, error) {
	const op = "postgres.(ConversationRepository).GetByUserID"

	builder := r.db.Builder.
		Select("id", "user1_id", "user2_id", "created_at", "updated_at").
		From(conversationTable).
		Where(sq.Or{
			sq.And{sq.Eq{user1IDColumn: userID}, sq.Expr(deletedAtUser1Column + " IS NULL")},
			sq.And{sq.Eq{user2IDColumn: userID}, sq.Expr(deletedAtUser2Column + " IS NULL")},
		}).
		OrderBy(updatedAtColumn + " DESC")

	if limit > 0 {
		builder = builder.Limit(limit)
	}
	if offset > 0 {
		builder = builder.Offset(offset)
	}

	query, args, err := builder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: query: %w", op, err)
	}
	defer rows.Close()

	out := make([]*aggregate.Conversation, 0)
	for rows.Next() {
		var d repodto.ConversationDTO
		if err = rows.Scan(d.ScanDest()...); err != nil {
			return nil, fmt.Errorf("%s: scan: %w", op, err)
		}
		out = append(out, d.ToAggregate())
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate: %w", op, err)
	}
	return out, nil
}

func (r *ConversationRepository) DeleteInbox(ctx context.Context, userID uuid.UUID) error {
	const op = "postgres.(ConversationRepository).DeleteInbox"

	now := time.Now()
	query, args, err := r.db.Builder.
		Update(conversationTable).
		Set(deletedAtUser1Column, sq.Expr("CASE WHEN user1_id = ? THEN COALESCE(deleted_at_user1, ?) ELSE deleted_at_user1 END", userID, now)).
		Set(deletedAtUser2Column, sq.Expr("CASE WHEN user2_id = ? THEN COALESCE(deleted_at_user2, ?) ELSE deleted_at_user2 END", userID, now)).
		Set(updatedAtColumn, now).
		Where(sq.Or{sq.Eq{user1IDColumn: userID}, sq.Eq{user2IDColumn: userID}}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: execute: %w", op, err)
	}
	return nil
}

func (r *ConversationRepository) DeleteByIDForUser(ctx context.Context, convID uuid.UUID, userID uuid.UUID) error {
	const op = "postgres.(ConversationRepository).DeleteByIDForUser"

	now := time.Now()
	query, args, err := r.db.Builder.
		Update(conversationTable).
		Set(deletedAtUser1Column, sq.Expr("CASE WHEN user1_id = ? THEN COALESCE(deleted_at_user1, ?) ELSE deleted_at_user1 END", userID, now)).
		Set(deletedAtUser2Column, sq.Expr("CASE WHEN user2_id = ? THEN COALESCE(deleted_at_user2, ?) ELSE deleted_at_user2 END", userID, now)).
		Set(updatedAtColumn, now).
		Where(sq.And{sq.Eq{idColumn: convID}, sq.Or{sq.Eq{user1IDColumn: userID}, sq.Eq{user2IDColumn: userID}}}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	result, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: execute: %w", op, err)
	}
	if result.RowsAffected() == 0 {
		return repoerrs.ErrConversationNotFound
	}
	return nil
}

func (r *ConversationRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	const op = "postgres.(ConversationRepository).DeleteByID"

	now := time.Now()
	query, args, err := r.db.Builder.
		Update(conversationTable).
		Set(deletedAtUser1Column, sq.Expr("COALESCE(deleted_at_user1, ?)", now)).
		Set(deletedAtUser2Column, sq.Expr("COALESCE(deleted_at_user2, ?)", now)).
		Set(updatedAtColumn, now).
		Where(sq.Eq{idColumn: id}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	result, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: execute: %w", op, err)
	}
	if result.RowsAffected() == 0 {
		return repoerrs.ErrConversationNotFound
	}

	return nil
}

func (r *ConversationRepository) getByUsers(ctx context.Context, op string, user1ID, user2ID uuid.UUID) (*aggregate.Conversation, error) {
	query, args, err := r.db.Builder.
		Select("id", "user1_id", "user2_id", "created_at", "updated_at").
		From(conversationTable).
		Where(sq.Eq{user1IDColumn: user1ID, user2IDColumn: user2ID}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build select query: %w", op, err)
	}

	var d repodto.ConversationDTO
	if err = r.db.QueryRow(ctx, query, args...).Scan(d.ScanDest()...); err != nil {
		if postgres.NoRowsFound(err) {
			return nil, repoerrs.ErrConversationNotFound
		}
		return nil, fmt.Errorf("%s: select after conflict: %w", op, err)
	}
	return d.ToAggregate(), nil
}

// orderedUUIDs returns the two UUIDs in the order required by the DB constraint (user1_id < user2_id).
// UUID comparison is byte-by-byte, matching PostgreSQL's native UUID ordering.
func orderedUUIDs(a, b uuid.UUID) (uuid.UUID, uuid.UUID) {
	if bytes.Compare(a[:], b[:]) < 0 {
		return a, b
	}
	return b, a
}
