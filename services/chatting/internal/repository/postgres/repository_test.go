package postgres_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v3"

	sharedpg "github.com/estmaxime/parkly/services/shared/storage/postgres"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/chatting/internal/repository/errs"
	"github.com/estmaxime/parkly/services/chatting/internal/repository/postgres"
)

var (
	conversationCols = []string{"id", "user1_id", "user2_id", "created_at", "updated_at", "deleted_at_user1", "deleted_at_user2"}
	messageCols      = []string{
		"id", "conversation_id", "sender_id", "client_message_id", "content", "status", "sent_at", "is_edited", "edited_at",
	}
)

func newMockDB(t *testing.T) (*sharedpg.DB, pgxmock.PgxPoolIface) {
	t.Helper()

	mock, err := pgxmock.NewPool(pgxmock.QueryMatcherOption(pgxmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("pgxmock: %v", err)
	}

	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unfulfilled expectations: %v", err)
		}

		mock.Close()
	})

	return &sharedpg.DB{Pool: mock, Builder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)}, mock
}

func anyArgs(n int) []any {
	args := make([]any, n)
	for i := range args {
		args[i] = pgxmock.AnyArg()
	}

	return args
}

func TestConversationGetOrCreate(t *testing.T) {
	t.Parallel()

	for name, created := range map[string]bool{"new": true, "existing": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			db, mock := newMockDB(t)
			a, b := uuid.New(), uuid.New()
			now := time.Now()
			convID := uuid.New()

			// Squirrel passes uuid.UUID arguments on as their string form (driver.Valuer).
			// The pair is stored in uuid order, whatever order it came in.
			low, high := a, b
			if high.String() < low.String() {
				low, high = high, low
			}

			mock.ExpectQuery(`INSERT INTO conversations .* ON CONFLICT \(user1_id, user2_id\) DO UPDATE .* RETURNING .*\(xmax = 0\)`).
				WithArgs(pgxmock.AnyArg(), low, high, pgxmock.AnyArg(), pgxmock.AnyArg()).
				WillReturnRows(pgxmock.NewRows(append(conversationCols, "created")).
					AddRow(convID, low, high, now, now, nil, nil, created))

			conv, gotCreated, err := postgres.NewConversationRepository(db).GetOrCreate(t.Context(), b, a)
			if err != nil {
				t.Fatalf("GetOrCreate: %v", err)
			}

			if gotCreated != created || conv.ID.UUID() != convID || conv.User1ID.UUID() != low {
				t.Fatalf("unexpected result: %+v created=%v", conv, gotCreated)
			}
		})
	}
}

func TestConversationGetByIDNotFound(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	mock.ExpectQuery(`SELECT .* FROM conversations WHERE id = \$1`).WithArgs(pgxmock.AnyArg()).WillReturnError(pgx.ErrNoRows)

	_, err := postgres.NewConversationRepository(db).GetByID(t.Context(), uuid.New())
	if !errors.Is(err, repoerrs.ErrConversationNotFound) {
		t.Fatalf("expected ErrConversationNotFound, got %v", err)
	}
}

func TestConversationInbox(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	userID, otherID := uuid.New(), uuid.New()
	now := time.Now()
	withMessage, withoutMessage, msgID := uuid.New(), uuid.New(), uuid.New()
	clientID := "c-1"

	cols := append(append(append([]string{}, conversationCols...), messageCols...), "unread")
	mock.ExpectQuery(`WITH page AS .* LIMIT \$2 OFFSET \$3 .* LEFT JOIN LATERAL .* LEFT JOIN LATERAL .*count`).
		WithArgs(userID, 20, 40).
		WillReturnRows(pgxmock.NewRows(cols).
			AddRow(withMessage, userID, otherID, now, now, nil, nil,
				&msgID, &withMessage, &otherID, &clientID, ptr("hi"), ptr("delivered"), &now, ptr(false), nil,
				int64(2)).
			AddRow(withoutMessage, userID, otherID, now, now, nil, nil,
				nil, nil, nil, nil, nil, nil, nil, nil, nil,
				int64(0)))

	items, err := postgres.NewConversationRepository(db).Inbox(t.Context(), userID, 20, 40)
	if err != nil {
		t.Fatalf("Inbox: %v", err)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first, second := items[0], items[1]
	if first.Conversation.ID.UUID() != withMessage || first.UnreadCount != 2 || first.LastMessage == nil ||
		first.LastMessage.ID.UUID() != msgID || first.LastMessage.Status != entity.MessageStatusDelivered {
		t.Fatalf("unexpected first item: %+v", first)
	}

	if second.LastMessage != nil || second.UnreadCount != 0 {
		t.Fatalf("expected no last message, got %+v", second)
	}
}

func TestConversationRemoveFromInbox(t *testing.T) {
	t.Parallel()

	t.Run("updates only the caller's column", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		mock.ExpectExec(`UPDATE conversations SET deleted_at_user1 = CASE WHEN user1_id = \$1 .* deleted_at_user2 = CASE WHEN user2_id = \$3`).
			WithArgs(anyArgs(7)...).
			WillReturnResult(pgxmock.NewResult("UPDATE", 1))

		if err := postgres.NewConversationRepository(db).RemoveFromInbox(t.Context(), uuid.New(), uuid.New()); err != nil {
			t.Fatalf("RemoveFromInbox: %v", err)
		}
	})

	t.Run("no row is not found", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		mock.ExpectExec(`UPDATE conversations`).WithArgs(anyArgs(7)...).WillReturnResult(pgxmock.NewResult("UPDATE", 0))

		err := postgres.NewConversationRepository(db).RemoveFromInbox(t.Context(), uuid.New(), uuid.New())
		if !errors.Is(err, repoerrs.ErrConversationNotFound) {
			t.Fatalf("expected ErrConversationNotFound, got %v", err)
		}
	})
}

func newMessage(t *testing.T, clientID *string) *aggregate.Message {
	t.Helper()

	msg, err := aggregate.NewMessage(entity.NewConversationID(), entity.NewUserID(), "hello")
	if err != nil {
		t.Fatalf("NewMessage: %v", err)
	}

	msg.ClientMessageID = clientID

	return msg
}

func TestMessageCreate(t *testing.T) {
	t.Parallel()

	t.Run("a new message bumps the conversation", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		msg := newMessage(t, ptr("c-1"))

		mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
		mock.ExpectExec(`INSERT INTO messages .* ON CONFLICT \(sender_id, client_message_id\) DO NOTHING`).
			WithArgs(anyArgs(8)...).
			WillReturnResult(pgxmock.NewResult("INSERT", 1))
		mock.ExpectExec(`UPDATE conversations SET updated_at = \$1 WHERE id = \$2`).
			WithArgs(msg.SentAt, msg.ConversationID.String()).
			WillReturnResult(pgxmock.NewResult("UPDATE", 1))
		mock.ExpectCommit()
		mock.ExpectRollback()

		stored, created, err := postgres.NewMessageRepository(db).Create(t.Context(), msg)
		if err != nil || !created || stored != msg {
			t.Fatalf("Create: %v created=%v", err, created)
		}
	})

	t.Run("a repeated client_message_id returns the stored message", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		msg := newMessage(t, ptr("c-1"))
		storedID := uuid.New()
		now := time.Now()

		mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
		mock.ExpectExec(`INSERT INTO messages`).WithArgs(anyArgs(8)...).WillReturnResult(pgxmock.NewResult("INSERT", 0))
		mock.ExpectQuery(`SELECT .* FROM messages WHERE \(client_message_id = \$1 AND sender_id = \$2 AND deleted_at IS NULL\)`).
			WithArgs("c-1", msg.SenderID.String()).
			WillReturnRows(pgxmock.NewRows(messageCols).AddRow(storedID, msg.ConversationID.UUID(), msg.SenderID.UUID(),
				ptr("c-1"), "hello", "sent", now, false, nil))
		mock.ExpectCommit()
		mock.ExpectRollback()

		stored, created, err := postgres.NewMessageRepository(db).Create(t.Context(), msg)
		if err != nil || created || stored.ID.UUID() != storedID {
			t.Fatalf("Create: %v created=%v stored=%+v", err, created, stored)
		}
	})

	t.Run("a client_message_id of a deleted message is taken", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		msg := newMessage(t, ptr("c-1"))

		mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
		mock.ExpectExec(`INSERT INTO messages`).WithArgs(anyArgs(8)...).WillReturnResult(pgxmock.NewResult("INSERT", 0))
		mock.ExpectQuery(`SELECT .* FROM messages`).WithArgs(anyArgs(2)...).WillReturnError(pgx.ErrNoRows)
		mock.ExpectRollback()

		_, _, err := postgres.NewMessageRepository(db).Create(t.Context(), msg)
		if !errors.Is(err, repoerrs.ErrClientMessageIDTaken) {
			t.Fatalf("expected ErrClientMessageIDTaken, got %v", err)
		}
	})

	t.Run("a check violation is invalid input", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)

		mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
		mock.ExpectExec(`INSERT INTO messages`).WithArgs(anyArgs(8)...).
			WillReturnError(&pgconn.PgError{Code: "23514", ConstraintName: "message_client_message_id_length"})
		mock.ExpectRollback()

		_, _, err := postgres.NewMessageRepository(db).Create(t.Context(), newMessage(t, nil))
		if !errors.Is(err, repoerrs.ErrInvalidInput) {
			t.Fatalf("expected ErrInvalidInput, got %v", err)
		}
	})
}

func TestMessageListByConversation(t *testing.T) {
	t.Parallel()

	t.Run("pages before the cursor by (sent_at, id)", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		convID, before := uuid.New(), uuid.New()
		cursorAt := time.Now()
		older := uuid.New()

		mock.ExpectQuery(`SELECT sent_at FROM messages WHERE conversation_id = \$1 AND id = \$2`).
			WithArgs(convID.String(), before.String()).
			WillReturnRows(pgxmock.NewRows([]string{"sent_at"}).AddRow(cursorAt))
		mock.ExpectQuery(`SELECT .* FROM messages WHERE \(conversation_id = \$1 AND deleted_at IS NULL\) `+
			`AND \(sent_at, id\) < \(\$2, \$3\) ORDER BY sent_at DESC, id DESC LIMIT 2`).
			WithArgs(convID.String(), cursorAt, before).
			WillReturnRows(pgxmock.NewRows(messageCols).
				AddRow(older, convID, uuid.New(), nil, "older", "read", cursorAt.Add(-time.Minute), false, nil))

		msgs, err := postgres.NewMessageRepository(db).ListByConversation(t.Context(), convID, &before, 2)
		if err != nil || len(msgs) != 1 || msgs[0].ID.UUID() != older {
			t.Fatalf("ListByConversation: %v %+v", err, msgs)
		}
	})

	t.Run("without a cursor starts at the newest", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		convID := uuid.New()

		mock.ExpectQuery(`SELECT .* FROM messages WHERE \(conversation_id = \$1 AND deleted_at IS NULL\) ORDER BY sent_at DESC, id DESC LIMIT 20`).
			WithArgs(convID.String()).
			WillReturnRows(pgxmock.NewRows(messageCols))

		msgs, err := postgres.NewMessageRepository(db).ListByConversation(t.Context(), convID, nil, 20)
		if err != nil || len(msgs) != 0 {
			t.Fatalf("ListByConversation: %v %+v", err, msgs)
		}
	})

	t.Run("a cursor outside the conversation is not found", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		before := uuid.New()

		mock.ExpectQuery(`SELECT sent_at FROM messages`).WithArgs(anyArgs(2)...).WillReturnError(pgx.ErrNoRows)

		_, err := postgres.NewMessageRepository(db).ListByConversation(t.Context(), uuid.New(), &before, 20)
		if !errors.Is(err, repoerrs.ErrCursorNotFound) {
			t.Fatalf("expected ErrCursorNotFound, got %v", err)
		}
	})
}

func TestMessageMarkDelivered(t *testing.T) {
	t.Parallel()

	t.Run("moves a sent message on", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		id := uuid.New()
		mock.ExpectExec(`UPDATE messages SET status = \$1 WHERE \(id = \$2 AND status = \$3 AND deleted_at IS NULL\)`).
			WithArgs("delivered", id.String(), "sent").
			WillReturnResult(pgxmock.NewResult("UPDATE", 1))

		if err := postgres.NewMessageRepository(db).MarkDelivered(t.Context(), id); err != nil {
			t.Fatalf("MarkDelivered: %v", err)
		}
	})

	t.Run("anything past sent is not found", func(t *testing.T) {
		t.Parallel()

		db, mock := newMockDB(t)
		mock.ExpectExec(`UPDATE messages`).WithArgs(anyArgs(3)...).WillReturnResult(pgxmock.NewResult("UPDATE", 0))

		if err := postgres.NewMessageRepository(db).MarkDelivered(t.Context(), uuid.New()); !errors.Is(err, repoerrs.ErrMessageNotFound) {
			t.Fatalf("expected ErrMessageNotFound, got %v", err)
		}
	})
}

func TestMessageMarkReadSkipsOwnMessages(t *testing.T) {
	t.Parallel()

	db, mock := newMockDB(t)
	msgID, readerID := uuid.New(), uuid.New()
	mock.ExpectExec(`UPDATE messages SET status = \$1 WHERE \(id = \$2 AND sender_id <> \$3 AND status <> \$4 AND deleted_at IS NULL\)`).
		WithArgs("read", msgID.String(), readerID.String(), "read").
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	if err := postgres.NewMessageRepository(db).MarkRead(t.Context(), msgID, readerID); err != nil {
		t.Fatalf("MarkRead: %v", err)
	}
}

func ptr[T any](v T) *T {
	return &v
}
