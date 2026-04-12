package postgres

import (
	"bytes"
	"context"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	repodto "github.com/PureTeamLead/parkly/internal/infrastructure/repository/postgres/dto"
	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
)

type ConversationRepository struct {
	db *postgres.DB
}

func NewConversationRepository(db *postgres.DB) *ConversationRepository {
	return &ConversationRepository{db: db}
}

// GetOrCreate returns an existing conversation between two users, creating it if it doesn't exist.
// The user1_id < user2_id ordering constraint is enforced before insert.
func (r *ConversationRepository) GetOrCreate(ctx context.Context, userAID, userBID uuid.UUID) (*aggregate.Conversation, error) {
	const op = "postgres.(ConversationRepository).GetOrCreate"

	user1ID, user2ID := orderedUUIDs(userAID, userBID)
	now := time.Now()

	query, args, err := r.db.Builder.
		Insert(conversationTable).
		Columns(idColumn, user1IDColumn, user2IDColumn, createdAtColumn, updatedAtColumn).
		Values(uuid.New(), user1ID, user2ID, now, now).
		Suffix("ON CONFLICT (user1_id, user2_id) DO NOTHING RETURNING id, user1_id, user2_id, created_at, updated_at").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var d repodto.ConversationDTO
	if err = r.db.QueryRow(ctx, query, args...).Scan(d.ScanDest()...); err != nil {
		if postgres.NoRowsFound(err) {
			// Conflict: conversation already exists — fetch it.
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

// GetByUserID returns all conversations for a user ordered by most recently updated.
func (r *ConversationRepository) GetByUserID(ctx context.Context, userID uuid.UUID, limit, offset uint64) ([]*aggregate.Conversation, error) {
	const op = "postgres.(ConversationRepository).GetByUserID"

	builder := r.db.Builder.
		Select("id", "user1_id", "user2_id", "created_at", "updated_at").
		From(conversationTable).
		Where(sq.Or{sq.Eq{user1IDColumn: userID}, sq.Eq{user2IDColumn: userID}}).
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
