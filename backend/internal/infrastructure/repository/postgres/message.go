package postgres

import (
	"context"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	repodto "github.com/PureTeamLead/parkly/internal/infrastructure/repository/postgres/dto"
	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
)

type MessageRepository struct {
	db *postgres.DB
}

func NewMessageRepository(db *postgres.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

// Create inserts a new message and bumps the parent conversation's updated_at in a single transaction.
func (r *MessageRepository) Create(ctx context.Context, msg *aggregate.Message) error {
	const op = "postgres.(MessageRepository).Create"

	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%s: begin tx: %w", op, err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	msgQuery, msgArgs, err := r.db.Builder.
		Insert(messageTable).
		Columns(idColumn, conversationIDColumn, senderIDColumn, contentColumn, statusColumn, sentAtColumn, isEditedColumn).
		Values(
			msg.ID.UUID(),
			msg.ConversationID.UUID(),
			msg.SenderID.UUID(),
			msg.Content,
			string(msg.Status),
			msg.SentAt,
			msg.IsEdited,
		).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build insert: %w", op, err)
	}

	if _, err = tx.Exec(ctx, msgQuery, msgArgs...); err != nil {
		return fmt.Errorf("%s: insert message: %w", op, err)
	}

	convQuery, convArgs, err := r.db.Builder.
		Update(conversationTable).
		Set(updatedAtColumn, time.Now()).
		Where(sq.Eq{idColumn: msg.ConversationID.UUID()}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build conversation update: %w", op, err)
	}

	if _, err = tx.Exec(ctx, convQuery, convArgs...); err != nil {
		return fmt.Errorf("%s: bump conversation updated_at: %w", op, err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: commit: %w", op, err)
	}
	return nil
}

func (r *MessageRepository) GetByID(ctx context.Context, id uuid.UUID) (*aggregate.Message, error) {
	const op = "postgres.(MessageRepository).GetByID"

	query, args, err := r.db.Builder.
		Select("id", "conversation_id", "sender_id", "content", "status", "sent_at", "is_edited", "edited_at").
		From(messageTable).
		Where(sq.And{sq.Eq{idColumn: id}, sq.Expr(deletedAtColumn + " IS NULL")}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var d repodto.MessageDTO
	if err = r.db.QueryRow(ctx, query, args...).Scan(d.ScanDest()...); err != nil {
		if postgres.NoRowsFound(err) {
			return nil, repoerrs.ErrMessageNotFound
		}
		return nil, fmt.Errorf("%s: execute: %w", op, err)
	}
	return d.ToAggregate(), nil
}

// GetByConversationID returns paginated messages ordered newest first.
// Soft-deleted messages are excluded.
func (r *MessageRepository) GetByConversationID(ctx context.Context, convID uuid.UUID, limit, offset uint64) ([]*aggregate.Message, error) {
	const op = "postgres.(MessageRepository).GetByConversationID"

	builder := r.db.Builder.
		Select("id", "conversation_id", "sender_id", "content", "status", "sent_at", "is_edited", "edited_at").
		From(messageTable).
		Where(sq.And{sq.Eq{conversationIDColumn: convID}, sq.Expr(deletedAtColumn + " IS NULL")}).
		OrderBy(sentAtColumn + " DESC")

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

	out := make([]*aggregate.Message, 0)
	for rows.Next() {
		var d repodto.MessageDTO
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

// MarkDelivered transitions a message status from 'sent' to 'delivered'.
func (r *MessageRepository) MarkDelivered(ctx context.Context, id uuid.UUID) error {
	const op = "postgres.(MessageRepository).MarkDelivered"

	query, args, err := r.db.Builder.
		Update(messageTable).
		Set(statusColumn, string(entity.MessageStatusDelivered)).
		Where(sq.And{
			sq.Eq{idColumn: id},
			sq.Eq{statusColumn: string(entity.MessageStatusSent)},
			sq.Expr(deletedAtColumn + " IS NULL"),
		}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	tag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: execute: %w", op, err)
	}
	if tag.RowsAffected() == 0 {
		return repoerrs.ErrMessageNotFound
	}
	return nil
}

// MarkRead transitions a single message to 'read' status.
// The operation is a no-op (returns ErrMessageNotFound) if:
//   - the message does not exist or is soft-deleted
//   - readerID is the sender (you cannot read your own message)
//   - the message is already marked 'read'
func (r *MessageRepository) MarkRead(ctx context.Context, msgID, readerID uuid.UUID) error {
	const op = "postgres.(MessageRepository).MarkRead"

	query, args, err := r.db.Builder.
		Update(messageTable).
		Set(statusColumn, string(entity.MessageStatusRead)).
		Where(sq.And{
			sq.Eq{idColumn: msgID},
			sq.NotEq{senderIDColumn: readerID},
			sq.NotEq{statusColumn: string(entity.MessageStatusRead)},
			sq.Expr(deletedAtColumn + " IS NULL"),
		}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	tag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: execute: %w", op, err)
	}
	if tag.RowsAffected() == 0 {
		return repoerrs.ErrMessageNotFound
	}
	return nil
}

// Edit updates the content of a message and marks it as edited.
func (r *MessageRepository) Edit(ctx context.Context, id uuid.UUID, content string) error {
	const op = "postgres.(MessageRepository).Edit"

	now := time.Now()
	query, args, err := r.db.Builder.
		Update(messageTable).
		Set(contentColumn, content).
		Set(isEditedColumn, true).
		Set(editedAtColumn, now).
		Where(sq.And{sq.Eq{idColumn: id}, sq.Expr(deletedAtColumn + " IS NULL")}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	tag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: execute: %w", op, err)
	}
	if tag.RowsAffected() == 0 {
		return repoerrs.ErrMessageNotFound
	}
	return nil
}

// Delete soft-deletes a message by setting deleted_at.
func (r *MessageRepository) Delete(ctx context.Context, id uuid.UUID) error {
	const op = "postgres.(MessageRepository).Delete"

	query, args, err := r.db.Builder.
		Update(messageTable).
		Set(deletedAtColumn, time.Now()).
		Where(sq.And{sq.Eq{idColumn: id}, sq.Expr(deletedAtColumn + " IS NULL")}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	tag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: execute: %w", op, err)
	}
	if tag.RowsAffected() == 0 {
		return repoerrs.ErrMessageNotFound
	}
	return nil
}

// GetUnreadCount returns the number of unread messages in a conversation
// that were not sent by the given user.
func (r *MessageRepository) GetUnreadCount(ctx context.Context, convID, readerID uuid.UUID) (int64, error) {
	const op = "postgres.(MessageRepository).GetUnreadCount"

	query, args, err := r.db.Builder.
		Select("COUNT(*)").
		From(messageTable).
		Where(sq.And{
			sq.Eq{conversationIDColumn: convID},
			sq.NotEq{senderIDColumn: readerID},
			sq.NotEq{statusColumn: string(entity.MessageStatusRead)},
			sq.Expr(deletedAtColumn + " IS NULL"),
		}).
		ToSql()
	if err != nil {
		return 0, fmt.Errorf("%s: build query: %w", op, err)
	}

	var count int64
	if err = r.db.QueryRow(ctx, query, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("%s: execute: %w", op, err)
	}
	return count, nil
}
