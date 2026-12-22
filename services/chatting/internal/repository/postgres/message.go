package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	sq "github.com/Masterminds/squirrel"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/chatting/internal/repository/errs"
	repodto "github.com/estmaxime/parkly/services/chatting/internal/repository/postgres/dto"
)

// MessageRepository stores messages in Postgres.
type MessageRepository struct {
	db *postgres.DB
}

// NewMessageRepository returns a MessageRepository on db.
func NewMessageRepository(db *postgres.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

// Create stores the message and moves its conversation's updated_at to the
// message's sent_at, in one transaction. When the sender already stored a
// message with the same client_message_id, nothing is written and that
// message comes back with created false; if it has since been deleted,
// Create returns errs.ErrClientMessageIDTaken.
func (r *MessageRepository) Create(ctx context.Context, msg *aggregate.Message) (*aggregate.Message, bool, error) {
	const op = "postgres.(MessageRepository).Create"

	stored, created := msg, true

	err := r.db.InTx(ctx, postgres.ReadCommitted, func(tx pgx.Tx) error {
		inserted, err := r.insert(ctx, tx, msg)
		if err != nil {
			return err
		}

		if !inserted {
			// Only a client_message_id can conflict: ids are random.
			created = false
			stored, err = r.getByClientMessageID(ctx, tx, msg.SenderID.UUID(), *msg.ClientMessageID)

			return err
		}

		query, args, err := r.db.Builder.
			Update(conversationTable).
			Set(updatedAtColumn, msg.SentAt).
			Where(sq.Eq{idColumn: msg.ConversationID.UUID()}).
			ToSql()
		if err != nil {
			return fmt.Errorf("build conversation update: %w", err)
		}

		if _, err = tx.Exec(ctx, query, args...); err != nil {
			return fmt.Errorf("bump conversation updated_at: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, false, fmt.Errorf("%s: %w", op, err)
	}

	return stored, created, nil
}

// GetByID returns the message unless it doesn't exist or is deleted.
func (r *MessageRepository) GetByID(ctx context.Context, id uuid.UUID) (*aggregate.Message, error) {
	const op = "postgres.(MessageRepository).GetByID"

	query, args, err := r.db.Builder.
		Select(messageColumns).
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

// ListByConversation returns up to limit messages of the conversation, newest
// first, leaving out deleted ones. With before, it returns only messages sent
// before that message, by (sent_at, id), so pages don't shift as new messages
// arrive; before may be a deleted message, but must belong to the
// conversation (errs.ErrCursorNotFound otherwise).
func (r *MessageRepository) ListByConversation(
	ctx context.Context, convID uuid.UUID, before *uuid.UUID, limit int,
) ([]*aggregate.Message, error) {
	const op = "postgres.(MessageRepository).ListByConversation"

	builder := r.db.Builder.
		Select(messageColumns).
		From(messageTable).
		Where(sq.And{sq.Eq{conversationIDColumn: convID}, sq.Expr(deletedAtColumn + " IS NULL")}).
		OrderBy(sentAtColumn+" DESC", idColumn+" DESC").
		Limit(uint64(max(limit, 0)))

	if before != nil {
		cursorSentAt, err := r.cursorSentAt(ctx, convID, *before)
		if err != nil {
			return nil, err
		}

		builder = builder.Where(sq.Expr("("+sentAtColumn+", "+idColumn+") < (?, ?)", cursorSentAt, *before))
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

	out := make([]*aggregate.Message, 0, limit)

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

// MarkDelivered moves a message from sent to delivered. It returns
// errs.ErrMessageNotFound when the message is deleted or already past sent.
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

	return r.execOne(ctx, op, query, args)
}

// MarkRead marks a message read. It returns errs.ErrMessageNotFound when the
// message is deleted, already read, or readerID sent it.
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

	return r.execOne(ctx, op, query, args)
}

// Edit replaces a message's content and records when.
func (r *MessageRepository) Edit(ctx context.Context, id uuid.UUID, content string, editedAt time.Time) error {
	const op = "postgres.(MessageRepository).Edit"

	query, args, err := r.db.Builder.
		Update(messageTable).
		Set(contentColumn, content).
		Set(isEditedColumn, true).
		Set(editedAtColumn, editedAt).
		Where(sq.And{sq.Eq{idColumn: id}, sq.Expr(deletedAtColumn + " IS NULL")}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	return r.execOne(ctx, op, query, args)
}

// Delete soft-deletes a message.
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

	return r.execOne(ctx, op, query, args)
}

// insert writes the message unless the sender already used its
// client_message_id, and reports whether it did.
func (r *MessageRepository) insert(ctx context.Context, tx pgx.Tx, msg *aggregate.Message) (bool, error) {
	query, args, err := r.db.Builder.
		Insert(messageTable).
		Columns(idColumn, conversationIDColumn, senderIDColumn, clientMessageColumn,
			contentColumn, statusColumn, sentAtColumn, isEditedColumn).
		Values(msg.ID.UUID(), msg.ConversationID.UUID(), msg.SenderID.UUID(), msg.ClientMessageID,
			msg.Content, string(msg.Status), msg.SentAt, msg.IsEdited).
		Suffix("ON CONFLICT (" + senderIDColumn + ", " + clientMessageColumn + ") DO NOTHING").
		ToSql()
	if err != nil {
		return false, fmt.Errorf("build insert: %w", err)
	}

	tag, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return false, fmt.Errorf("insert message: %w", translate(err))
	}

	return tag.RowsAffected() == 1, nil
}

// getByClientMessageID returns the sender's message with that client_message_id.
func (r *MessageRepository) getByClientMessageID(
	ctx context.Context, tx pgx.Tx, senderID uuid.UUID, clientMessageID string,
) (*aggregate.Message, error) {
	const op = "postgres.(MessageRepository).getByClientMessageID"

	query, args, err := r.db.Builder.
		Select(messageColumns).
		From(messageTable).
		Where(sq.And{
			sq.Eq{senderIDColumn: senderID, clientMessageColumn: clientMessageID},
			sq.Expr(deletedAtColumn + " IS NULL"),
		}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var d repodto.MessageDTO
	if err = tx.QueryRow(ctx, query, args...).Scan(d.ScanDest()...); err != nil {
		if postgres.NoRowsFound(err) {
			return nil, repoerrs.ErrClientMessageIDTaken
		}

		return nil, fmt.Errorf("%s: execute: %w", op, err)
	}

	return d.ToAggregate(), nil
}

// cursorSentAt returns when the cursor message was sent, deleted or not.
func (r *MessageRepository) cursorSentAt(ctx context.Context, convID, msgID uuid.UUID) (time.Time, error) {
	const op = "postgres.(MessageRepository).cursorSentAt"

	query, args, err := r.db.Builder.
		Select(sentAtColumn).
		From(messageTable).
		Where(sq.Eq{idColumn: msgID, conversationIDColumn: convID}).
		ToSql()
	if err != nil {
		return time.Time{}, fmt.Errorf("%s: build query: %w", op, err)
	}

	var sentAt time.Time
	if err = r.db.QueryRow(ctx, query, args...).Scan(&sentAt); err != nil {
		if postgres.NoRowsFound(err) {
			return time.Time{}, repoerrs.ErrCursorNotFound
		}

		return time.Time{}, fmt.Errorf("%s: execute: %w", op, err)
	}

	return sentAt, nil
}

// execOne runs an update that must change exactly one row, and returns
// errs.ErrMessageNotFound when it changed none.
func (r *MessageRepository) execOne(ctx context.Context, op, query string, args []any) error {
	tag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: execute: %w", op, translate(err))
	}

	if tag.RowsAffected() == 0 {
		return repoerrs.ErrMessageNotFound
	}

	return nil
}
