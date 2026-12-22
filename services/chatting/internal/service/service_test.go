package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/chatting/internal/repository/errs"
	"github.com/estmaxime/parkly/services/chatting/internal/service"
	"github.com/estmaxime/parkly/services/chatting/internal/service/dto"
	"github.com/estmaxime/parkly/services/chatting/internal/service/errs"
	repomocks "github.com/estmaxime/parkly/services/chatting/mocks/repository"
)

// txKey marks the context fakeTx gives, so inTx can tell it.
type txKey struct{}

// fakeTx runs a "transaction" without a database.
type fakeTx struct{}

func (fakeTx) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(context.WithValue(ctx, txKey{}, true))
}

// inTx matches the context of a call inside a transaction.
func inTx() gomock.Matcher {
	return gomock.Cond(func(ctx context.Context) bool { return ctx.Value(txKey{}) != nil })
}

type fixture struct {
	convRepo    *repomocks.MockConversationRepository
	userService *repomocks.MockUserService
	msgRepo     *repomocks.MockMessageRepository
	events      *repomocks.MockEventPublisher
	convs       *service.ConversationService
	messages    *service.MessageService
	me, them    uuid.UUID
	conv        *aggregate.Conversation
}

func newFixture(t *testing.T) fixture {
	t.Helper()

	ctrl := gomock.NewController(t)
	f := fixture{
		convRepo:    repomocks.NewMockConversationRepository(ctrl),
		userService: repomocks.NewMockUserService(ctrl),
		msgRepo:     repomocks.NewMockMessageRepository(ctrl),
		events:      repomocks.NewMockEventPublisher(ctrl),
		convs:       nil,
		messages:    nil,
		me:          uuid.New(),
		them:        uuid.New(),
		conv:        nil,
	}
	f.convs = service.NewConversationService(f.convRepo, f.userService)
	f.messages = service.NewMessageService(fakeTx{}, f.msgRepo, f.convs, f.events)
	f.conv = &aggregate.Conversation{
		ID: entity.NewConversationID(), User1ID: entity.UserID(f.me), User2ID: entity.UserID(f.them),
		CreatedAt: time.Now(), UpdatedAt: time.Now(), DeletedAtUser1: nil, DeletedAtUser2: nil,
	}

	return f
}

// expectConversation lets the next GetByID return f.conv.
func (f fixture) expectConversation() {
	f.convRepo.EXPECT().GetByID(gomock.Any(), f.conv.ID.UUID()).Return(f.conv, nil)
}

func expectErr(t *testing.T, err, sentinel error) {
	t.Helper()

	if !errors.Is(err, sentinel) {
		t.Fatalf("expected %v, got %v", sentinel, err)
	}

	var appErr *errs.AppError
	if !errors.As(err, &appErr) || appErr.Message == "" {
		t.Fatalf("expected an *errs.AppError with a message, got %#v", err)
	}
}

func TestStart(t *testing.T) {
	t.Parallel()

	t.Run("not with yourself", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		_, _, err := f.convs.Start(t.Context(), f.me, f.me)
		expectErr(t, err, errs.ErrorSelfConversation)
	})

	t.Run("user service unavailable", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.userService.EXPECT().UserExists(gomock.Any(), f.them).
			Return(false, errs.ErrDependencyUnavailable("unavailable", errors.New("no contract")))

		_, _, err := f.convs.Start(t.Context(), f.me, f.them)
		expectErr(t, err, errs.ErrorDependencyUnavailable)
	})

	t.Run("unknown recipient", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.userService.EXPECT().UserExists(gomock.Any(), f.them).Return(false, nil)

		_, _, err := f.convs.Start(t.Context(), f.me, f.them)
		expectErr(t, err, errs.ErrorUserNotFound)
	})

	for name, created := range map[string]bool{"new": true, "existing": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			f.userService.EXPECT().UserExists(gomock.Any(), f.them).Return(true, nil)
			f.convRepo.EXPECT().GetOrCreate(gomock.Any(), f.me, f.them).Return(f.conv, created, nil)

			conv, gotCreated, err := f.convs.Start(t.Context(), f.me, f.them)
			if err != nil || conv != f.conv || gotCreated != created {
				t.Fatalf("Start: %v %v", err, gotCreated)
			}
		})
	}
}

func TestGet(t *testing.T) {
	t.Parallel()

	t.Run("participant", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.expectConversation()

		if conv, err := f.convs.Get(t.Context(), f.conv.ID.UUID(), f.them); err != nil || conv != f.conv {
			t.Fatalf("Get: %v", err)
		}
	})

	t.Run("someone else's is forbidden", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.expectConversation()

		_, err := f.convs.Get(t.Context(), f.conv.ID.UUID(), uuid.New())
		expectErr(t, err, errs.ErrorNotParticipant)
	})

	t.Run("missing is not found", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.convRepo.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(nil, repoerrs.ErrConversationNotFound)

		_, err := f.convs.Get(t.Context(), uuid.New(), f.me)
		expectErr(t, err, errs.ErrorConversationNotFound)
	})

	t.Run("removed from my inbox is not found for me only", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		removed := time.Now()
		f.conv.DeletedAtUser1 = &removed
		f.convRepo.EXPECT().GetByID(gomock.Any(), f.conv.ID.UUID()).Return(f.conv, nil).Times(2)

		_, err := f.convs.Get(t.Context(), f.conv.ID.UUID(), f.me)
		expectErr(t, err, errs.ErrorConversationNotFound)

		if _, err = f.convs.Get(t.Context(), f.conv.ID.UUID(), f.them); err != nil {
			t.Fatalf("the other participant still sees it: %v", err)
		}
	})
}

func TestDelete(t *testing.T) {
	t.Parallel()

	t.Run("an admin needn't take part", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.expectConversation()
		f.convRepo.EXPECT().Delete(gomock.Any(), f.conv.ID.UUID()).Return(nil)

		if _, err := f.convs.Delete(t.Context(), f.conv.ID.UUID(), uuid.New(), true); err != nil {
			t.Fatalf("Delete: %v", err)
		}
	})

	t.Run("a user must", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.expectConversation()

		_, err := f.convs.Delete(t.Context(), f.conv.ID.UUID(), uuid.New(), false)
		expectErr(t, err, errs.ErrorNotParticipant)
	})
}

func TestRemoveFromInbox(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	f.expectConversation()
	f.convRepo.EXPECT().RemoveFromInbox(gomock.Any(), f.conv.ID.UUID(), f.me).Return(nil)

	if err := f.convs.RemoveFromInbox(t.Context(), f.conv.ID.UUID(), f.me); err != nil {
		t.Fatalf("RemoveFromInbox: %v", err)
	}
}

func TestDeleteAllOfUser(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	f.convRepo.EXPECT().DeleteByUser(gomock.Any(), f.me).Return(nil)

	if err := f.convs.DeleteAllOfUser(t.Context(), f.me); err != nil {
		t.Errorf("DeleteAllOfUser() = %v", err)
	}

	f.convRepo.EXPECT().DeleteByUser(gomock.Any(), f.me).Return(errors.New("connection lost"))
	expectErr(t, f.convs.DeleteAllOfUser(t.Context(), f.me), errs.ErrorInternal)
}

func (f fixture) stored(content string, clientID *string) *aggregate.Message {
	return &aggregate.Message{
		ID: entity.NewMessageID(), ConversationID: f.conv.ID, SenderID: entity.UserID(f.me), ClientMessageID: clientID,
		Content: content, Status: entity.MessageStatusSent, SentAt: time.Now(), IsEdited: false, EditedAt: nil,
	}
}

func TestSend(t *testing.T) {
	t.Parallel()

	clientID := "c-1"

	t.Run("stores a trimmed message and its event in one transaction", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.expectConversation()
		f.msgRepo.EXPECT().Create(inTx(), gomock.Any()).DoAndReturn(
			func(_ any, msg *aggregate.Message) (*aggregate.Message, bool, error) {
				if msg.Content != "hi" || msg.ClientMessageID == nil || *msg.ClientMessageID != clientID {
					t.Errorf("unexpected message to store: %+v", msg)
				}

				return msg, true, nil
			})
		f.events.EXPECT().MessageSent(inTx(), gomock.Any(), f.them).DoAndReturn(
			func(_ any, msg *aggregate.Message, _ uuid.UUID) error {
				if msg.Content != "hi" || msg.ConversationID != f.conv.ID {
					t.Errorf("unexpected message in the event: %+v", msg)
				}

				return nil
			})

		sent, err := f.messages.Send(t.Context(), f.conv.ID.UUID(), f.me, "  hi  ", &clientID)
		if err != nil || !sent.Created || sent.RecipientID != f.them {
			t.Fatalf("Send: %v %+v", err, sent)
		}
	})

	t.Run("fails when the event can't be saved", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		stored := f.stored("hi", nil)
		f.expectConversation()
		f.msgRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(stored, true, nil)
		f.events.EXPECT().MessageSent(gomock.Any(), stored, f.them).Return(errors.New("outbox"))

		sent, err := f.messages.Send(t.Context(), f.conv.ID.UUID(), f.me, "hi", nil)
		expectErr(t, err, errs.ErrorInternal)

		if sent.Message != nil {
			t.Errorf("Send returned %+v, want nothing", sent)
		}
	})

	t.Run("a repeat returns the stored message without an event", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		stored := f.stored("hi", &clientID)
		f.expectConversation()
		f.msgRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(stored, false, nil)

		sent, err := f.messages.Send(t.Context(), f.conv.ID.UUID(), f.me, "hi ", &clientID)
		if err != nil || sent.Created || sent.Message != stored {
			t.Fatalf("Send: %v %+v", err, sent)
		}
	})

	t.Run("the same client_message_id for other content conflicts", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.expectConversation()
		f.msgRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(f.stored("first", &clientID), false, nil)

		_, err := f.messages.Send(t.Context(), f.conv.ID.UUID(), f.me, "second", &clientID)
		expectErr(t, err, errs.ErrorClientMessageIDReused)
	})

	t.Run("the client_message_id of a deleted message conflicts", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.expectConversation()
		f.msgRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil, false, repoerrs.ErrClientMessageIDTaken)

		_, err := f.messages.Send(t.Context(), f.conv.ID.UUID(), f.me, "x", &clientID)
		expectErr(t, err, errs.ErrorClientMessageIDReused)
	})

	t.Run("blank content", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.expectConversation()

		_, err := f.messages.Send(t.Context(), f.conv.ID.UUID(), f.me, "   ", nil)
		expectErr(t, err, errs.ErrorEmptyContent)
	})

	t.Run("not a participant", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.expectConversation()

		_, err := f.messages.Send(t.Context(), f.conv.ID.UUID(), uuid.New(), "x", nil)
		expectErr(t, err, errs.ErrorNotParticipant)
	})
}

func TestList(t *testing.T) {
	t.Parallel()

	t.Run("passes the cursor on", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		before := uuid.New()

		f.expectConversation()
		f.msgRepo.EXPECT().ListByConversation(gomock.Any(), f.conv.ID.UUID(), &before, 10).Return(nil, nil)

		if _, err := f.messages.List(t.Context(), f.conv.ID.UUID(), f.me, &before, 10); err != nil {
			t.Fatalf("List: %v", err)
		}
	})

	t.Run("a cursor outside the conversation is invalid input", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		before := uuid.New()

		f.expectConversation()
		f.msgRepo.EXPECT().ListByConversation(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, repoerrs.ErrCursorNotFound)

		_, err := f.messages.List(t.Context(), f.conv.ID.UUID(), f.me, &before, 10)
		expectErr(t, err, errs.ErrorInvalidInput)
	})
}

func TestDeleteMessage(t *testing.T) {
	t.Parallel()

	t.Run("the sender deletes it and the recipient is to be told", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		msg := f.stored("x", nil)
		f.msgRepo.EXPECT().GetByID(gomock.Any(), msg.ID.UUID()).Return(msg, nil)
		f.expectConversation()
		f.msgRepo.EXPECT().Delete(gomock.Any(), msg.ID.UUID()).Return(nil)

		deleted, err := f.messages.Delete(t.Context(), msg.ID.UUID(), f.me)
		if err != nil || deleted.NotifyID != f.them {
			t.Fatalf("Delete: %v %+v", err, deleted)
		}
	})

	t.Run("only the sender", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		msg := f.stored("x", nil)
		f.msgRepo.EXPECT().GetByID(gomock.Any(), msg.ID.UUID()).Return(msg, nil)

		_, err := f.messages.Delete(t.Context(), msg.ID.UUID(), f.them)
		expectErr(t, err, errs.ErrorNotMessageSender)
	})

	t.Run("missing", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.msgRepo.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(nil, repoerrs.ErrMessageNotFound)

		_, err := f.messages.Delete(t.Context(), uuid.New(), f.me)
		expectErr(t, err, errs.ErrorMessageNotFound)
	})
}

func TestMarkRead(t *testing.T) {
	t.Parallel()

	t.Run("the recipient reads it and the sender is to be told", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		msg := f.stored("x", nil)
		f.msgRepo.EXPECT().GetByID(gomock.Any(), msg.ID.UUID()).Return(msg, nil)
		f.expectConversation()
		f.msgRepo.EXPECT().MarkRead(gomock.Any(), msg.ID.UUID(), f.them).Return(nil)

		read, err := f.messages.MarkRead(t.Context(), msg.ID.UUID(), f.them)
		if err != nil || read.NotifyID != f.me || read.Message.Status != entity.MessageStatusRead {
			t.Fatalf("MarkRead: %v %+v", err, read)
		}
	})

	t.Run("not your own", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		msg := f.stored("x", nil)
		f.msgRepo.EXPECT().GetByID(gomock.Any(), msg.ID.UUID()).Return(msg, nil)
		f.expectConversation()

		_, err := f.messages.MarkRead(t.Context(), msg.ID.UUID(), f.me)
		expectErr(t, err, errs.ErrorInvalidInput)
	})
}

func TestEdit(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	msg := f.stored("x", nil)
	f.msgRepo.EXPECT().GetByID(gomock.Any(), msg.ID.UUID()).Return(msg, nil)
	f.expectConversation()
	f.msgRepo.EXPECT().Edit(gomock.Any(), msg.ID.UUID(), "new", gomock.Any()).Return(nil)

	edited, err := f.messages.Edit(t.Context(), msg.ID.UUID(), f.me, " new ")
	if err != nil || edited.Message.EditedAt == nil || edited.NotifyID != f.them {
		t.Fatalf("Edit: %v %+v", err, edited)
	}
}

func TestInbox(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	items := []dto.InboxItem{{Conversation: f.conv, LastMessage: nil, UnreadCount: 1}}
	f.convRepo.EXPECT().Inbox(gomock.Any(), f.me, 20, 0).Return(items, nil)

	got, err := f.convs.Inbox(t.Context(), f.me, 20, 0)
	if err != nil || len(got) != 1 {
		t.Fatalf("Inbox: %v %+v", err, got)
	}
}
