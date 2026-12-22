package postgres

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	sq "github.com/Masterminds/squirrel"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	repoerrs "github.com/estmaxime/parkly/services/chatting/internal/repository/errs"
	repodto "github.com/estmaxime/parkly/services/chatting/internal/repository/postgres/dto"
	"github.com/estmaxime/parkly/services/chatting/internal/service/dto"
)

// ConversationRepository stores conversations in Postgres.
type ConversationRepository struct {
	db *postgres.DB
}

// NewConversationRepository returns a ConversationRepository on db.
func NewConversationRepository(db *postgres.DB) *ConversationRepository {
	return &ConversationRepository{db: db}
}

// GetOrCreate returns the conversation between the two users, creating it if
// they have none. An existing one comes back into both inbox. created reports
// whether this call created it.
func (r *ConversationRepository) GetOrCreate(
	ctx context.Context, userAID, userBID uuid.UUID,
) (*aggregate.Conversation, bool, error) {
	const op = "postgres.(ConversationRepository).GetOrCreate"

	pair := orderedPair(userAID, userBID)
	user1ID, user2ID := pair[0], pair[1]
	now := time.Now()

	query, args, err := r.db.Builder.
		Insert(conversationTable).
		Columns(idColumn, user1IDColumn, user2IDColumn, createdAtColumn, updatedAtColumn).
		Values(uuid.Must(uuid.NewV7()), user1ID, user2ID, now, now).
		Suffix(getOrCreateSuffix).
		ToSql()
	if err != nil {
		return nil, false, fmt.Errorf("%s: build query: %w", op, err)
	}

	var (
		d       repodto.ConversationDTO
		created bool
	)

	if err = r.db.QueryRow(ctx, query, args...).Scan(append(d.ScanDest(), &created)...); err != nil {
		return nil, false, fmt.Errorf("%s: execute: %w", op, translate(err))
	}

	return d.ToAggregate(), created, nil
}

// GetByID returns the conversation, including who removed it from their inbox.
func (r *ConversationRepository) GetByID(ctx context.Context, id uuid.UUID) (*aggregate.Conversation, error) {
	const op = "postgres.(ConversationRepository).GetByID"

	query, args, err := r.db.Builder.
		Select(conversationColumns).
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

// Inbox returns one page of the user's inbox, most recently active first: the
// conversations they haven't removed, each with its last message and the
// number of the other participant's messages they haven't read.
func (r *ConversationRepository) Inbox(ctx context.Context, userID uuid.UUID, limit, offset int) ([]dto.InboxItem, error) {
	const op = "postgres.(ConversationRepository).Inbox"

	rows, err := r.db.Query(ctx, inboxQuery, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("%s: query: %w", op, err)
	}
	defer rows.Close()

	items := make([]dto.InboxItem, 0, limit)

	for rows.Next() {
		var (
			conv   repodto.ConversationDTO
			last   repodto.NullableMessageDTO
			unread int64
		)

		dest := append(conv.ScanDest(), last.ScanDest()...)
		if err = rows.Scan(append(dest, &unread)...); err != nil {
			return nil, fmt.Errorf("%s: scan: %w", op, err)
		}

		items = append(items, dto.InboxItem{
			Conversation: conv.ToAggregate(),
			LastMessage:  last.ToAggregate(),
			UnreadCount:  int(unread),
		})
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate: %w", op, err)
	}

	return items, nil
}

// PartnerIDs returns the other participant of every conversation in the user's inbox.
func (r *ConversationRepository) PartnerIDs(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	const op = "postgres.(ConversationRepository).PartnerIDs"

	rows, err := r.db.Query(ctx, partnersQuery, userID)
	if err != nil {
		return nil, fmt.Errorf("%s: query: %w", op, err)
	}
	defer rows.Close()

	var ids []uuid.UUID

	for rows.Next() {
		var id uuid.UUID
		if err = rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("%s: scan: %w", op, err)
		}

		ids = append(ids, id)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate: %w", op, err)
	}

	return ids, nil
}

// RemoveFromInbox removes the conversation from the user's inbox only. Once
// both users have removed it, a trigger deletes it with its messages.
func (r *ConversationRepository) RemoveFromInbox(ctx context.Context, convID, userID uuid.UUID) error {
	const op = "postgres.(ConversationRepository).RemoveFromInbox"

	now := time.Now()

	query, args, err := r.db.Builder.
		Update(conversationTable).
		Set(deletedAtUser1Column, sq.Expr(removeForUser1, userID, now)).
		Set(deletedAtUser2Column, sq.Expr(removeForUser2, userID, now)).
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

// Delete deletes the conversation and, by cascade, its messages.
func (r *ConversationRepository) Delete(ctx context.Context, id uuid.UUID) error {
	const op = "postgres.(ConversationRepository).Delete"

	query, args, err := r.db.Builder.
		Delete(conversationTable).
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

// DeleteByUser deletes the user's conversations. Their messages go with them (on delete cascade).
func (r *ConversationRepository) DeleteByUser(ctx context.Context, userID uuid.UUID) error {
	const op = "postgres.(ConversationRepository).DeleteByUser"

	query, args, err := r.db.Builder.
		Delete(conversationTable).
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

// orderedPair returns the two UUIDs in the order required by the DB constraint (user1_id < user2_id).
// UUID comparison is byte-by-byte, matching PostgreSQL's native UUID ordering.
func orderedPair(a, b uuid.UUID) [2]uuid.UUID {
	if bytes.Compare(a[:], b[:]) < 0 {
		return [2]uuid.UUID{a, b}
	}

	return [2]uuid.UUID{b, a}
}

// translate wraps a Postgres constraint error with its repository sentinel,
// and returns any other error as it is.
func translate(err error) error {
	sentinel := postgres.TranslatePostgresErr(err)
	if errors.Is(err, sentinel) {
		return err
	}

	return fmt.Errorf("%w: %w", sentinel, err)
}
