package application_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/PureTeamLead/parkly/internal/application"
	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/application/mocks"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func validConversationAggregate(user1ID, user2ID uuid.UUID) *aggregate.Conversation {
	return &aggregate.Conversation{
		ID:        entity.NewConversationID(),
		User1ID:   entity.UserID(user1ID),
		User2ID:   entity.UserID(user2ID),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func validMessageAggregate(t *testing.T, convID, senderID uuid.UUID, content string) *aggregate.Message {
	t.Helper()
	msg, err := aggregate.NewMessage(entity.ConversationID(convID), entity.UserID(senderID), content)
	require.NoError(t, err)
	return msg
}

type convDeps struct {
	repo     *mocks.MockConversationRepository
	cache    *mocks.MockConversationCache
	userRepo *mocks.MockConversationUserRepository
	svc      *application.ConversationService
}

func newConvDeps(t *testing.T) *convDeps {
	t.Helper()
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockConversationRepository(ctrl)
	cache := mocks.NewMockConversationCache(ctrl)
	userRepo := mocks.NewMockConversationUserRepository(ctrl)
	return &convDeps{
		repo:     repo,
		cache:    cache,
		userRepo: userRepo,
		svc:      application.NewConversationService(repo, cache, userRepo),
	}
}

type msgDeps struct {
	repo  *mocks.MockMessageRepository
	cache *mocks.MockMessageCache
	convs *mocks.MockConversationAccessor
	svc   *application.MessageService
}

func newMsgDeps(t *testing.T) *msgDeps {
	t.Helper()
	ctrl := gomock.NewController(t)
	repo := mocks.NewMockMessageRepository(ctrl)
	cache := mocks.NewMockMessageCache(ctrl)
	convs := mocks.NewMockConversationAccessor(ctrl)
	return &msgDeps{
		repo:  repo,
		cache: cache,
		convs: convs,
		svc:   application.NewMessageService(repo, cache, convs),
	}
}

var (
	errConvCacheMiss = errors.New("cache miss")
	errMsgCacheMiss  = errors.New("cache miss")
)

func TestConversationService_GetOrCreate(t *testing.T) {
	t.Parallel()

	t.Run("success caches conversation and invalidates both inboxes", func(t *testing.T) {
		t.Parallel()
		d := newConvDeps(t)
		senderID := uuid.New()
		recipientID := uuid.New()
		expected := validConversationAggregate(senderID, recipientID)

		recipient := &entity.User{}
		d.userRepo.EXPECT().GetByID(gomock.Any(), entity.UserID(recipientID)).Return(recipient, nil)
		d.repo.EXPECT().GetOrCreate(gomock.Any(), senderID, recipientID).Return(expected, nil)
		d.cache.EXPECT().SetConversation(gomock.Any(), expected).Return(nil)
		d.cache.EXPECT().InvalidateInbox(gomock.Any(), senderID).Return(nil)
		d.cache.EXPECT().InvalidateInbox(gomock.Any(), recipientID).Return(nil)

		result, err := d.svc.GetOrCreate(context.Background(), senderID, recipientID)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("same sender and recipient returns validation error and skips repo", func(t *testing.T) {
		t.Parallel()
		d := newConvDeps(t)
		userID := uuid.New()

		_, err := d.svc.GetOrCreate(context.Background(), userID, userID)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorSelfConversation)
	})

	t.Run("recipient not found is mapped to UserNotFound", func(t *testing.T) {
		t.Parallel()
		d := newConvDeps(t)
		senderID := uuid.New()
		recipientID := uuid.New()

		d.userRepo.EXPECT().
			GetByID(gomock.Any(), entity.UserID(recipientID)).
			Return(nil, repoerrs.ErrUserNotFound)

		_, err := d.svc.GetOrCreate(context.Background(), senderID, recipientID)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorUserNotFound)
	})
}

func TestConversationService_GetConversation(t *testing.T) {
	t.Parallel()

	t.Run("returns repo conversation for participant", func(t *testing.T) {
		t.Parallel()
		d := newConvDeps(t)
		userID := uuid.New()
		expected := validConversationAggregate(userID, uuid.New())
		convID := expected.ID.UUID()

		d.repo.EXPECT().GetByIDForUser(gomock.Any(), convID, userID).Return(expected, nil)

		result, err := d.svc.GetConversation(context.Background(), convID, userID)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("repo not found is mapped", func(t *testing.T) {
		t.Parallel()
		d := newConvDeps(t)

		d.repo.EXPECT().
			GetByIDForUser(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, repoerrs.ErrConversationNotFound)

		_, err := d.svc.GetConversation(context.Background(), uuid.New(), uuid.New())
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorConversationNotFound)
	})
}

func TestConversationService_GetInbox(t *testing.T) {
	t.Parallel()

	t.Run("offset zero cache hit bypasses repo", func(t *testing.T) {
		t.Parallel()
		d := newConvDeps(t)
		userID := uuid.New()
		expected := []*aggregate.Conversation{validConversationAggregate(userID, uuid.New())}

		d.cache.EXPECT().GetInbox(gomock.Any(), userID).Return(expected, nil)

		result, err := d.svc.GetInbox(context.Background(), userID, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("offset zero cache miss falls back to repo and caches result", func(t *testing.T) {
		t.Parallel()
		d := newConvDeps(t)
		userID := uuid.New()
		expected := []*aggregate.Conversation{validConversationAggregate(userID, uuid.New())}

		gomock.InOrder(
			d.cache.EXPECT().GetInbox(gomock.Any(), userID).Return(nil, errConvCacheMiss),
			d.repo.EXPECT().
				GetByUserID(gomock.Any(), userID, uint64(20), uint64(0)).
				Return(expected, nil),
			d.cache.EXPECT().SetInbox(gomock.Any(), userID, expected).Return(nil),
		)

		result, err := d.svc.GetInbox(context.Background(), userID, 20, 0)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("non-zero offset bypasses cache entirely", func(t *testing.T) {
		t.Parallel()
		d := newConvDeps(t)
		userID := uuid.New()
		expected := []*aggregate.Conversation{validConversationAggregate(userID, uuid.New())}

		d.repo.EXPECT().
			GetByUserID(gomock.Any(), userID, uint64(10), uint64(5)).
			Return(expected, nil)

		result, err := d.svc.GetInbox(context.Background(), userID, 10, 5)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})
}

func TestConversationService_DeleteInbox(t *testing.T) {
	t.Parallel()
	d := newConvDeps(t)
	userID := uuid.New()

	d.repo.EXPECT().DeleteInbox(gomock.Any(), userID).Return(nil)
	d.cache.EXPECT().InvalidateInbox(gomock.Any(), userID).Return(nil)

	err := d.svc.DeleteInbox(context.Background(), userID)
	require.NoError(t, err)
}

func TestConversationService_DeleteConversation(t *testing.T) {
	t.Parallel()

	t.Run("cache hit deletes conversation and invalidates participant caches", func(t *testing.T) {
		t.Parallel()
		d := newConvDeps(t)
		user1ID := uuid.New()
		user2ID := uuid.New()
		conv := validConversationAggregate(user1ID, user2ID)
		convID := conv.ID.UUID()

		gomock.InOrder(
			d.cache.EXPECT().GetConversation(gomock.Any(), convID).Return(conv, nil),
			d.repo.EXPECT().DeleteByID(gomock.Any(), convID).Return(nil),
			d.cache.EXPECT().InvalidateConversation(gomock.Any(), convID, user1ID, user2ID).Return(nil),
		)

		err := d.svc.DeleteConversation(context.Background(), convID)
		require.NoError(t, err)
	})

	t.Run("repo not found during lookup is mapped", func(t *testing.T) {
		t.Parallel()
		d := newConvDeps(t)
		convID := uuid.New()

		d.cache.EXPECT().GetConversation(gomock.Any(), convID).Return(nil, errConvCacheMiss)
		d.repo.EXPECT().GetByID(gomock.Any(), convID).Return(nil, repoerrs.ErrConversationNotFound)

		err := d.svc.DeleteConversation(context.Background(), convID)
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorConversationNotFound)
	})
}

func TestMessageService_SendMessage(t *testing.T) {
	t.Parallel()

	t.Run("success persists message and updates caches", func(t *testing.T) {
		t.Parallel()
		d := newMsgDeps(t)
		convID := uuid.New()
		senderID := uuid.New()
		recipientID := uuid.New()
		conv := validConversationAggregate(senderID, recipientID)

		d.convs.EXPECT().GetConversation(gomock.Any(), convID, senderID).Return(conv, nil)
		d.repo.EXPECT().
			Create(gomock.Any(), gomock.Cond(func(m *aggregate.Message) bool {
				return m.ConversationID.UUID() == convID &&
					m.SenderID.UUID() == senderID &&
					m.Content == "hello there" &&
					m.Status == entity.MessageStatusSent
			})).
			Return(nil)
		d.cache.EXPECT().AddMessage(gomock.Any(), gomock.Any()).Return(nil)
		d.cache.EXPECT().IncrUnread(gomock.Any(), convID, recipientID).Return(nil)
		d.cache.EXPECT().InvalidateConversationMessages(gomock.Any(), convID).Return(nil)

		result, err := d.svc.SendMessage(context.Background(), convID, senderID, "hello there")
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, "hello there", result.Content)
	})

	t.Run("empty content maps to validation error", func(t *testing.T) {
		t.Parallel()
		d := newMsgDeps(t)
		convID := uuid.New()
		senderID := uuid.New()

		d.convs.EXPECT().
			GetConversation(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(validConversationAggregate(senderID, uuid.New()), nil)

		_, err := d.svc.SendMessage(context.Background(), convID, senderID, "   ")
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorEmptyContent)
	})

	t.Run("non-participant cannot send message", func(t *testing.T) {
		t.Parallel()
		d := newMsgDeps(t)

		d.convs.EXPECT().
			GetConversation(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, apperrs.ErrConversationNotFound("nope"))

		_, err := d.svc.SendMessage(context.Background(), uuid.New(), uuid.New(), "hi")
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorConversationNotFound)
	})
}

func TestMessageService_GetMessages(t *testing.T) {
	t.Parallel()

	t.Run("cache hit bypasses repo", func(t *testing.T) {
		t.Parallel()
		d := newMsgDeps(t)
		convID := uuid.New()
		userID := uuid.New()
		expected := []*aggregate.Message{validMessageAggregate(t, convID, userID, "cached")}

		d.convs.EXPECT().
			GetConversation(gomock.Any(), convID, userID).
			Return(validConversationAggregate(userID, uuid.New()), nil)
		d.cache.EXPECT().
			GetMessages(gomock.Any(), convID, uint64(25), uint64(5)).
			Return(expected, nil)

		result, err := d.svc.GetMessages(context.Background(), convID, userID, 25, 5)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("cache miss queries repo and warms message cache", func(t *testing.T) {
		t.Parallel()
		d := newMsgDeps(t)
		convID := uuid.New()
		userID := uuid.New()
		expected := []*aggregate.Message{
			validMessageAggregate(t, convID, userID, "one"),
			validMessageAggregate(t, convID, uuid.New(), "two"),
		}

		d.convs.EXPECT().
			GetConversation(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(validConversationAggregate(userID, uuid.New()), nil)
		d.cache.EXPECT().
			GetMessages(gomock.Any(), convID, uint64(10), uint64(0)).
			Return(nil, errMsgCacheMiss)
		d.repo.EXPECT().
			GetByConversationID(gomock.Any(), convID, uint64(10), uint64(0)).
			Return(expected, nil)
		d.cache.EXPECT().AddMessage(gomock.Any(), gomock.Any()).Times(len(expected)).Return(nil)

		result, err := d.svc.GetMessages(context.Background(), convID, userID, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})
}

func TestMessageService_MarkRead(t *testing.T) {
	t.Parallel()

	d := newMsgDeps(t)
	convID := uuid.New()
	msgID := uuid.New()
	readerID := uuid.New()

	msg := validMessageAggregate(t, convID, uuid.New(), "hello")
	msg.ID = entity.MessageID(msgID)

	gomock.InOrder(
		d.cache.EXPECT().GetMessage(gomock.Any(), msgID).Return(msg, nil),
		d.repo.EXPECT().MarkRead(gomock.Any(), msgID, readerID).Return(nil),
		d.cache.EXPECT().
			UpdateMessage(gomock.Any(), gomock.Cond(func(m *aggregate.Message) bool {
				return m.Status == entity.MessageStatusRead
			})).
			Return(nil),
		d.cache.EXPECT().DecrUnread(gomock.Any(), convID, readerID).Return(nil),
	)

	err := d.svc.MarkRead(context.Background(), msgID, readerID)
	require.NoError(t, err)
}

func TestMessageService_EditMessage(t *testing.T) {
	t.Parallel()

	t.Run("non-sender cannot edit message", func(t *testing.T) {
		t.Parallel()
		d := newMsgDeps(t)
		msg := validMessageAggregate(t, uuid.New(), uuid.New(), "original")

		d.cache.EXPECT().GetMessage(gomock.Any(), msg.ID.UUID()).Return(msg, nil)

		err := d.svc.EditMessage(context.Background(), msg.ID.UUID(), uuid.New(), "updated")
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorNotMessageSender)
	})

	t.Run("valid edit updates repo and cache", func(t *testing.T) {
		t.Parallel()
		d := newMsgDeps(t)
		senderID := uuid.New()
		msg := validMessageAggregate(t, uuid.New(), senderID, "original")

		d.cache.EXPECT().GetMessage(gomock.Any(), msg.ID.UUID()).Return(msg, nil)
		d.repo.EXPECT().Edit(gomock.Any(), msg.ID.UUID(), "updated content").Return(nil)
		d.cache.EXPECT().
			UpdateMessage(gomock.Any(), gomock.Cond(func(m *aggregate.Message) bool {
				return m.Content == "updated content" && m.IsEdited && m.EditedAt != nil
			})).
			Return(nil)

		err := d.svc.EditMessage(context.Background(), msg.ID.UUID(), senderID, "updated content")
		require.NoError(t, err)
	})
}

func TestMessageService_DeleteMessage(t *testing.T) {
	t.Parallel()

	t.Run("non-sender cannot delete message", func(t *testing.T) {
		t.Parallel()
		d := newMsgDeps(t)
		msg := validMessageAggregate(t, uuid.New(), uuid.New(), "to keep")

		d.cache.EXPECT().GetMessage(gomock.Any(), msg.ID.UUID()).Return(msg, nil)

		err := d.svc.DeleteMessage(context.Background(), msg.ID.UUID(), uuid.New())
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorNotMessageSender)
	})

	t.Run("success removes cached message entry", func(t *testing.T) {
		t.Parallel()
		d := newMsgDeps(t)
		senderID := uuid.New()
		msg := validMessageAggregate(t, uuid.New(), senderID, "remove me")

		d.cache.EXPECT().GetMessage(gomock.Any(), msg.ID.UUID()).Return(msg, nil)
		d.repo.EXPECT().Delete(gomock.Any(), msg.ID.UUID()).Return(nil)
		d.cache.EXPECT().
			RemoveMessage(gomock.Any(), msg.ID.UUID(), msg.ConversationID.UUID()).
			Return(nil)

		err := d.svc.DeleteMessage(context.Background(), msg.ID.UUID(), senderID)
		require.NoError(t, err)
	})
}

func TestMessageService_MarkDelivered(t *testing.T) {
	t.Parallel()

	d := newMsgDeps(t)
	msg := validMessageAggregate(t, uuid.New(), uuid.New(), "delivery")

	d.repo.EXPECT().MarkDelivered(gomock.Any(), msg.ID.UUID()).Return(nil)
	d.cache.EXPECT().GetMessage(gomock.Any(), msg.ID.UUID()).Return(msg, nil)
	d.cache.EXPECT().
		UpdateMessage(gomock.Any(), gomock.Cond(func(m *aggregate.Message) bool {
			return m.Status == entity.MessageStatusDelivered
		})).
		Return(nil)

	err := d.svc.MarkDelivered(context.Background(), msg.ID.UUID())
	require.NoError(t, err)
}

func TestMessageService_GetUnreadCount(t *testing.T) {
	t.Parallel()

	t.Run("positive cached count is returned directly", func(t *testing.T) {
		t.Parallel()
		d := newMsgDeps(t)
		convID := uuid.New()
		readerID := uuid.New()

		d.convs.EXPECT().
			GetConversation(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(validConversationAggregate(readerID, uuid.New()), nil)
		d.cache.EXPECT().GetUnreadCount(gomock.Any(), convID, readerID).Return(int64(3), nil)
		// repo.GetUnreadCount must NOT be called

		count, err := d.svc.GetUnreadCount(context.Background(), convID, readerID)
		require.NoError(t, err)
		assert.Equal(t, int64(3), count)
	})

	t.Run("zero cached count falls back to repo", func(t *testing.T) {
		t.Parallel()
		d := newMsgDeps(t)
		convID := uuid.New()
		readerID := uuid.New()

		d.convs.EXPECT().
			GetConversation(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(validConversationAggregate(readerID, uuid.New()), nil)
		d.cache.EXPECT().GetUnreadCount(gomock.Any(), convID, readerID).Return(int64(0), nil)
		d.repo.EXPECT().GetUnreadCount(gomock.Any(), convID, readerID).Return(int64(5), nil)

		count, err := d.svc.GetUnreadCount(context.Background(), convID, readerID)
		require.NoError(t, err)
		assert.Equal(t, int64(5), count)
	})

	t.Run("cache error is returned as internal error", func(t *testing.T) {
		t.Parallel()
		d := newMsgDeps(t)

		d.convs.EXPECT().
			GetConversation(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(validConversationAggregate(uuid.New(), uuid.New()), nil)
		d.cache.EXPECT().
			GetUnreadCount(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(int64(0), errors.New("redis down"))

		_, err := d.svc.GetUnreadCount(context.Background(), uuid.New(), uuid.New())
		require.Error(t, err)
		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorInternal)
		assert.True(t, strings.Contains(appErr.Message, "failed to read unread count from cache"))
	})
}
