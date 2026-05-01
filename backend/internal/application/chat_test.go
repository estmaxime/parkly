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

func newConversationService(repo *mocks.FakeConversationRepo, cache *mocks.FakeConversationCache) *application.ConversationService {
	return application.NewConversationService(repo, cache, &mocks.FakeConversationUserRepo{})
}

func newMessageService(repo *mocks.FakeMessageRepo, cache *mocks.FakeMessageCache, convs *mocks.FakeConversationAccessor) *application.MessageService {
	return application.NewMessageService(repo, cache, convs)
}

func TestConversationService_GetOrCreate(t *testing.T) {
	t.Parallel()

	t.Run("success caches conversation and invalidates both inboxes", func(t *testing.T) {
		t.Parallel()

		senderID := uuid.New()
		recipientID := uuid.New()
		expected := validConversationAggregate(senderID, recipientID)

		setCalled := false
		var invalidated []uuid.UUID

		repo := &mocks.FakeConversationRepo{
			GetOrCreateFn: func(_ context.Context, userAID, userBID uuid.UUID) (*aggregate.Conversation, error) {
				assert.Equal(t, senderID, userAID)
				assert.Equal(t, recipientID, userBID)
				return expected, nil
			},
		}
		cache := &mocks.FakeConversationCache{
			SetConversationFn: func(_ context.Context, conv *aggregate.Conversation) error {
				setCalled = true
				assert.Equal(t, expected, conv)
				return nil
			},
			InvalidateInboxFn: func(_ context.Context, userID uuid.UUID) error {
				invalidated = append(invalidated, userID)
				return nil
			},
		}

		result, err := newConversationService(repo, cache).GetOrCreate(context.Background(), senderID, recipientID)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
		assert.True(t, setCalled)
		assert.ElementsMatch(t, []uuid.UUID{senderID, recipientID}, invalidated)
	})

	t.Run("same sender and recipient returns validation error", func(t *testing.T) {
		t.Parallel()

		userID := uuid.New()

		_, err := newConversationService(&mocks.FakeConversationRepo{}, &mocks.FakeConversationCache{}).
			GetOrCreate(context.Background(), userID, userID)
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorSelfConversation)
	})
}

func TestConversationService_GetConversation(t *testing.T) {
	t.Parallel()

	t.Run("returns repo conversation for participant", func(t *testing.T) {
		t.Parallel()

		userID := uuid.New()
		expected := validConversationAggregate(userID, uuid.New())

		repo := &mocks.FakeConversationRepo{
			GetByIDForUserFn: func(_ context.Context, convID, requesterID uuid.UUID) (*aggregate.Conversation, error) {
				assert.Equal(t, expected.ID.UUID(), convID)
				assert.Equal(t, userID, requesterID)
				return expected, nil
			},
		}

		result, err := newConversationService(repo, &mocks.FakeConversationCache{}).
			GetConversation(context.Background(), expected.ID.UUID(), userID)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})

	t.Run("repo not found is mapped", func(t *testing.T) {
		t.Parallel()

		repo := &mocks.FakeConversationRepo{
			GetByIDForUserFn: func(_ context.Context, _, _ uuid.UUID) (*aggregate.Conversation, error) {
				return nil, repoerrs.ErrConversationNotFound
			},
		}

		_, err := newConversationService(repo, &mocks.FakeConversationCache{}).
			GetConversation(context.Background(), uuid.New(), uuid.New())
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

		userID := uuid.New()
		expected := []*aggregate.Conversation{validConversationAggregate(userID, uuid.New())}
		repoCalled := false

		cache := &mocks.FakeConversationCache{
			GetInboxFn: func(_ context.Context, id uuid.UUID) ([]*aggregate.Conversation, error) {
				assert.Equal(t, userID, id)
				return expected, nil
			},
		}
		repo := &mocks.FakeConversationRepo{
			GetByUserIDFn: func(_ context.Context, _ uuid.UUID, _, _ uint64) ([]*aggregate.Conversation, error) {
				repoCalled = true
				return nil, nil
			},
		}

		result, err := newConversationService(repo, cache).GetInbox(context.Background(), userID, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
		assert.False(t, repoCalled)
	})

	t.Run("offset zero cache miss falls back to repo and caches result", func(t *testing.T) {
		t.Parallel()

		userID := uuid.New()
		expected := []*aggregate.Conversation{validConversationAggregate(userID, uuid.New())}
		setCalled := false

		repo := &mocks.FakeConversationRepo{
			GetByUserIDFn: func(_ context.Context, id uuid.UUID, limit, offset uint64) ([]*aggregate.Conversation, error) {
				assert.Equal(t, userID, id)
				assert.Equal(t, uint64(20), limit)
				assert.Equal(t, uint64(0), offset)
				return expected, nil
			},
		}
		cache := &mocks.FakeConversationCache{
			SetInboxFn: func(_ context.Context, id uuid.UUID, convs []*aggregate.Conversation) error {
				setCalled = true
				assert.Equal(t, userID, id)
				assert.Equal(t, expected, convs)
				return nil
			},
		}

		result, err := newConversationService(repo, cache).GetInbox(context.Background(), userID, 20, 0)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
		assert.True(t, setCalled)
	})

	t.Run("non-zero offset bypasses cache", func(t *testing.T) {
		t.Parallel()

		userID := uuid.New()
		expected := []*aggregate.Conversation{validConversationAggregate(userID, uuid.New())}

		cache := &mocks.FakeConversationCache{
			GetInboxFn: func(_ context.Context, _ uuid.UUID) ([]*aggregate.Conversation, error) {
				t.Fatal("cache should not be consulted for non-zero offsets")
				return nil, nil
			},
		}
		repo := &mocks.FakeConversationRepo{
			GetByUserIDFn: func(_ context.Context, id uuid.UUID, limit, offset uint64) ([]*aggregate.Conversation, error) {
				assert.Equal(t, userID, id)
				assert.Equal(t, uint64(10), limit)
				assert.Equal(t, uint64(5), offset)
				return expected, nil
			},
		}

		result, err := newConversationService(repo, cache).GetInbox(context.Background(), userID, 10, 5)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
	})
}

func TestConversationService_DeleteInbox(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	repoCalled := false
	cacheCalled := false

	repo := &mocks.FakeConversationRepo{
		DeleteInboxFn: func(_ context.Context, id uuid.UUID) error {
			repoCalled = true
			assert.Equal(t, userID, id)
			return nil
		},
	}
	cache := &mocks.FakeConversationCache{
		InvalidateInboxFn: func(_ context.Context, id uuid.UUID) error {
			cacheCalled = true
			assert.Equal(t, userID, id)
			return nil
		},
	}

	err := newConversationService(repo, cache).DeleteInbox(context.Background(), userID)
	require.NoError(t, err)
	assert.True(t, repoCalled)
	assert.True(t, cacheCalled)
}

func TestConversationService_DeleteConversation(t *testing.T) {
	t.Parallel()

	t.Run("cache hit deletes conversation and invalidates participant caches", func(t *testing.T) {
		t.Parallel()

		user1ID := uuid.New()
		user2ID := uuid.New()
		conv := validConversationAggregate(user1ID, user2ID)

		deleteCalled := false
		invalidateCalled := false

		cache := &mocks.FakeConversationCache{
			GetConversationFn: func(_ context.Context, id uuid.UUID) (*aggregate.Conversation, error) {
				assert.Equal(t, conv.ID.UUID(), id)
				return conv, nil
			},
			InvalidateConversationFn: func(_ context.Context, convID, gotUser1ID, gotUser2ID uuid.UUID) error {
				invalidateCalled = true
				assert.Equal(t, conv.ID.UUID(), convID)
				assert.Equal(t, user1ID, gotUser1ID)
				assert.Equal(t, user2ID, gotUser2ID)
				return nil
			},
		}
		repo := &mocks.FakeConversationRepo{
			GetByIDFn: func(_ context.Context, _ uuid.UUID) (*aggregate.Conversation, error) {
				t.Fatal("repo get by id should not be called on cache hit")
				return nil, nil
			},
			DeleteByIDFn: func(_ context.Context, convID uuid.UUID) error {
				deleteCalled = true
				assert.Equal(t, conv.ID.UUID(), convID)
				return nil
			},
		}

		err := newConversationService(repo, cache).DeleteConversation(context.Background(), conv.ID.UUID())
		require.NoError(t, err)
		assert.True(t, deleteCalled)
		assert.True(t, invalidateCalled)
	})

	t.Run("repo not found during lookup is mapped", func(t *testing.T) {
		t.Parallel()

		repo := &mocks.FakeConversationRepo{
			GetByIDFn: func(_ context.Context, _ uuid.UUID) (*aggregate.Conversation, error) {
				return nil, repoerrs.ErrConversationNotFound
			},
		}

		err := newConversationService(repo, &mocks.FakeConversationCache{}).
			DeleteConversation(context.Background(), uuid.New())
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

		convID := uuid.New()
		senderID := uuid.New()
		recipientID := uuid.New()
		conv := validConversationAggregate(senderID, recipientID)

		var created *aggregate.Message
		addCalled := false
		incrCalled := false
		invalidateCalled := false

		convs := &mocks.FakeConversationAccessor{
			GetConversationFn: func(_ context.Context, gotConvID, requesterID uuid.UUID) (*aggregate.Conversation, error) {
				assert.Equal(t, convID, gotConvID)
				assert.Equal(t, senderID, requesterID)
				return conv, nil
			},
		}
		repo := &mocks.FakeMessageRepo{
			CreateFn: func(_ context.Context, msg *aggregate.Message) error {
				created = msg
				assert.Equal(t, convID, msg.ConversationID.UUID())
				assert.Equal(t, senderID, msg.SenderID.UUID())
				assert.Equal(t, "hello there", msg.Content)
				assert.Equal(t, entity.MessageStatusSent, msg.Status)
				return nil
			},
		}
		cache := &mocks.FakeMessageCache{
			AddMessageFn: func(_ context.Context, msg *aggregate.Message) error {
				addCalled = true
				assert.Equal(t, created, msg)
				return nil
			},
			IncrUnreadFn: func(_ context.Context, gotConvID, readerID uuid.UUID) error {
				incrCalled = true
				assert.Equal(t, convID, gotConvID)
				assert.Equal(t, recipientID, readerID)
				return nil
			},
			InvalidateConversationMessagesFn: func(_ context.Context, gotConvID uuid.UUID) error {
				invalidateCalled = true
				assert.Equal(t, convID, gotConvID)
				return nil
			},
		}

		result, err := newMessageService(repo, cache, convs).SendMessage(context.Background(), convID, senderID, "hello there")
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, created, result)
		assert.True(t, addCalled)
		assert.True(t, incrCalled)
		assert.True(t, invalidateCalled)
	})

	t.Run("empty content maps to validation error", func(t *testing.T) {
		t.Parallel()

		convID := uuid.New()
		senderID := uuid.New()
		convs := &mocks.FakeConversationAccessor{
			GetConversationFn: func(_ context.Context, _, _ uuid.UUID) (*aggregate.Conversation, error) {
				return validConversationAggregate(senderID, uuid.New()), nil
			},
		}

		_, err := newMessageService(&mocks.FakeMessageRepo{}, &mocks.FakeMessageCache{}, convs).
			SendMessage(context.Background(), convID, senderID, "   ")
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorEmptyContent)
	})
}

func TestMessageService_GetMessages(t *testing.T) {
	t.Parallel()

	t.Run("cache hit bypasses repo", func(t *testing.T) {
		t.Parallel()

		convID := uuid.New()
		userID := uuid.New()
		expected := []*aggregate.Message{validMessageAggregate(t, convID, userID, "cached")}
		repoCalled := false

		convs := &mocks.FakeConversationAccessor{
			GetConversationFn: func(_ context.Context, gotConvID, requesterID uuid.UUID) (*aggregate.Conversation, error) {
				assert.Equal(t, convID, gotConvID)
				assert.Equal(t, userID, requesterID)
				return validConversationAggregate(userID, uuid.New()), nil
			},
		}
		cache := &mocks.FakeMessageCache{
			GetMessagesFn: func(_ context.Context, gotConvID uuid.UUID, limit, offset uint64) ([]*aggregate.Message, error) {
				assert.Equal(t, convID, gotConvID)
				assert.Equal(t, uint64(25), limit)
				assert.Equal(t, uint64(5), offset)
				return expected, nil
			},
		}
		repo := &mocks.FakeMessageRepo{
			GetByConversationIDFn: func(_ context.Context, _ uuid.UUID, _, _ uint64) ([]*aggregate.Message, error) {
				repoCalled = true
				return nil, nil
			},
		}

		result, err := newMessageService(repo, cache, convs).GetMessages(context.Background(), convID, userID, 25, 5)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
		assert.False(t, repoCalled)
	})

	t.Run("cache miss queries repo and warms message cache", func(t *testing.T) {
		t.Parallel()

		convID := uuid.New()
		userID := uuid.New()
		expected := []*aggregate.Message{
			validMessageAggregate(t, convID, userID, "one"),
			validMessageAggregate(t, convID, uuid.New(), "two"),
		}
		added := 0

		convs := &mocks.FakeConversationAccessor{
			GetConversationFn: func(_ context.Context, _, _ uuid.UUID) (*aggregate.Conversation, error) {
				return validConversationAggregate(userID, uuid.New()), nil
			},
		}
		repo := &mocks.FakeMessageRepo{
			GetByConversationIDFn: func(_ context.Context, gotConvID uuid.UUID, limit, offset uint64) ([]*aggregate.Message, error) {
				assert.Equal(t, convID, gotConvID)
				assert.Equal(t, uint64(10), limit)
				assert.Equal(t, uint64(0), offset)
				return expected, nil
			},
		}
		cache := &mocks.FakeMessageCache{
			AddMessageFn: func(_ context.Context, msg *aggregate.Message) error {
				added++
				assert.Contains(t, expected, msg)
				return nil
			},
		}

		result, err := newMessageService(repo, cache, convs).GetMessages(context.Background(), convID, userID, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, expected, result)
		assert.Equal(t, len(expected), added)
	})
}

func TestMessageService_MarkRead(t *testing.T) {
	t.Parallel()

	convID := uuid.New()
	msgID := uuid.New()
	readerID := uuid.New()
	repoCalled := false
	cacheUpdated := false
	decrCalled := false

	msg := validMessageAggregate(t, convID, uuid.New(), "hello")
	msg.ID = entity.MessageID(msgID)

	repo := &mocks.FakeMessageRepo{
		GetByIDFn: func(_ context.Context, gotMsgID uuid.UUID) (*aggregate.Message, error) {
			assert.Equal(t, msgID, gotMsgID)
			return msg, nil
		},
		MarkReadFn: func(_ context.Context, gotMsgID, gotReaderID uuid.UUID) error {
			repoCalled = true
			assert.Equal(t, msgID, gotMsgID)
			assert.Equal(t, readerID, gotReaderID)
			return nil
		},
	}
	cache := &mocks.FakeMessageCache{
		GetMessageFn: func(_ context.Context, gotMsgID uuid.UUID) (*aggregate.Message, error) {
			assert.Equal(t, msgID, gotMsgID)
			return msg, nil
		},
		UpdateMessageFn: func(_ context.Context, gotMsg *aggregate.Message) error {
			cacheUpdated = true
			assert.Equal(t, entity.MessageStatusRead, gotMsg.Status)
			return nil
		},
		DecrUnreadFn: func(_ context.Context, gotConvID, gotReaderID uuid.UUID) error {
			decrCalled = true
			assert.Equal(t, convID, gotConvID)
			assert.Equal(t, readerID, gotReaderID)
			return nil
		},
	}

	err := newMessageService(repo, cache, &mocks.FakeConversationAccessor{}).MarkRead(context.Background(), msgID, readerID)
	require.NoError(t, err)
	assert.True(t, repoCalled)
	assert.True(t, cacheUpdated)
	assert.True(t, decrCalled)
}

func TestMessageService_EditMessage(t *testing.T) {
	t.Parallel()

	t.Run("non-sender cannot edit message", func(t *testing.T) {
		t.Parallel()

		msg := validMessageAggregate(t, uuid.New(), uuid.New(), "original")

		cache := &mocks.FakeMessageCache{
			GetMessageFn: func(_ context.Context, id uuid.UUID) (*aggregate.Message, error) {
				assert.Equal(t, msg.ID.UUID(), id)
				return msg, nil
			},
		}

		err := newMessageService(&mocks.FakeMessageRepo{}, cache, &mocks.FakeConversationAccessor{}).
			EditMessage(context.Background(), msg.ID.UUID(), uuid.New(), "updated")
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorNotMessageSender)
	})

	t.Run("valid edit updates repo and cache", func(t *testing.T) {
		t.Parallel()

		senderID := uuid.New()
		msg := validMessageAggregate(t, uuid.New(), senderID, "original")

		repoCalled := false
		cacheUpdated := false

		repo := &mocks.FakeMessageRepo{
			EditFn: func(_ context.Context, id uuid.UUID, content string) error {
				repoCalled = true
				assert.Equal(t, msg.ID.UUID(), id)
				assert.Equal(t, "updated content", content)
				return nil
			},
		}
		cache := &mocks.FakeMessageCache{
			GetMessageFn: func(_ context.Context, _ uuid.UUID) (*aggregate.Message, error) {
				return msg, nil
			},
			UpdateMessageFn: func(_ context.Context, updated *aggregate.Message) error {
				cacheUpdated = true
				assert.Equal(t, msg.ID.UUID(), updated.ID.UUID())
				assert.Equal(t, "updated content", updated.Content)
				assert.True(t, updated.IsEdited)
				require.NotNil(t, updated.EditedAt)
				return nil
			},
		}

		err := newMessageService(repo, cache, &mocks.FakeConversationAccessor{}).
			EditMessage(context.Background(), msg.ID.UUID(), senderID, "updated content")
		require.NoError(t, err)
		assert.True(t, repoCalled)
		assert.True(t, cacheUpdated)
	})
}

func TestMessageService_DeleteMessage(t *testing.T) {
	t.Parallel()

	t.Run("non-sender cannot delete message", func(t *testing.T) {
		t.Parallel()

		msg := validMessageAggregate(t, uuid.New(), uuid.New(), "to keep")
		cache := &mocks.FakeMessageCache{
			GetMessageFn: func(_ context.Context, _ uuid.UUID) (*aggregate.Message, error) {
				return msg, nil
			},
		}

		err := newMessageService(&mocks.FakeMessageRepo{}, cache, &mocks.FakeConversationAccessor{}).
			DeleteMessage(context.Background(), msg.ID.UUID(), uuid.New())
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorNotMessageSender)
	})

	t.Run("success removes cached message entry", func(t *testing.T) {
		t.Parallel()

		senderID := uuid.New()
		msg := validMessageAggregate(t, uuid.New(), senderID, "remove me")
		deleteCalled := false
		removeCalled := false

		repo := &mocks.FakeMessageRepo{
			DeleteFn: func(_ context.Context, id uuid.UUID) error {
				deleteCalled = true
				assert.Equal(t, msg.ID.UUID(), id)
				return nil
			},
		}
		cache := &mocks.FakeMessageCache{
			GetMessageFn: func(_ context.Context, _ uuid.UUID) (*aggregate.Message, error) {
				return msg, nil
			},
			RemoveMessageFn: func(_ context.Context, msgID, convID uuid.UUID) error {
				removeCalled = true
				assert.Equal(t, msg.ID.UUID(), msgID)
				assert.Equal(t, msg.ConversationID.UUID(), convID)
				return nil
			},
		}

		err := newMessageService(repo, cache, &mocks.FakeConversationAccessor{}).
			DeleteMessage(context.Background(), msg.ID.UUID(), senderID)
		require.NoError(t, err)
		assert.True(t, deleteCalled)
		assert.True(t, removeCalled)
	})
}

func TestMessageService_MarkDelivered(t *testing.T) {
	t.Parallel()

	msg := validMessageAggregate(t, uuid.New(), uuid.New(), "delivery")
	updated := false

	repo := &mocks.FakeMessageRepo{
		MarkDeliveredFn: func(_ context.Context, id uuid.UUID) error {
			assert.Equal(t, msg.ID.UUID(), id)
			return nil
		},
	}
	cache := &mocks.FakeMessageCache{
		GetMessageFn: func(_ context.Context, id uuid.UUID) (*aggregate.Message, error) {
			assert.Equal(t, msg.ID.UUID(), id)
			return msg, nil
		},
		UpdateMessageFn: func(_ context.Context, updatedMsg *aggregate.Message) error {
			updated = true
			assert.Equal(t, entity.MessageStatusDelivered, updatedMsg.Status)
			return nil
		},
	}

	err := newMessageService(repo, cache, &mocks.FakeConversationAccessor{}).
		MarkDelivered(context.Background(), msg.ID.UUID())
	require.NoError(t, err)
	assert.True(t, updated)
}

func TestMessageService_GetUnreadCount(t *testing.T) {
	t.Parallel()

	t.Run("positive cached count is returned directly", func(t *testing.T) {
		t.Parallel()

		convID := uuid.New()
		readerID := uuid.New()
		repoCalled := false

		convs := &mocks.FakeConversationAccessor{
			GetConversationFn: func(_ context.Context, _, _ uuid.UUID) (*aggregate.Conversation, error) {
				return validConversationAggregate(readerID, uuid.New()), nil
			},
		}
		cache := &mocks.FakeMessageCache{
			GetUnreadCountFn: func(_ context.Context, gotConvID, gotReaderID uuid.UUID) (int64, error) {
				assert.Equal(t, convID, gotConvID)
				assert.Equal(t, readerID, gotReaderID)
				return 3, nil
			},
		}
		repo := &mocks.FakeMessageRepo{
			GetUnreadCountFn: func(_ context.Context, _, _ uuid.UUID) (int64, error) {
				repoCalled = true
				return 0, nil
			},
		}

		count, err := newMessageService(repo, cache, convs).GetUnreadCount(context.Background(), convID, readerID)
		require.NoError(t, err)
		assert.Equal(t, int64(3), count)
		assert.False(t, repoCalled)
	})

	t.Run("zero cached count falls back to repo", func(t *testing.T) {
		t.Parallel()

		convID := uuid.New()
		readerID := uuid.New()

		convs := &mocks.FakeConversationAccessor{
			GetConversationFn: func(_ context.Context, _, _ uuid.UUID) (*aggregate.Conversation, error) {
				return validConversationAggregate(readerID, uuid.New()), nil
			},
		}
		cache := &mocks.FakeMessageCache{
			GetUnreadCountFn: func(_ context.Context, gotConvID, gotReaderID uuid.UUID) (int64, error) {
				assert.Equal(t, convID, gotConvID)
				assert.Equal(t, readerID, gotReaderID)
				return 0, nil
			},
		}
		repo := &mocks.FakeMessageRepo{
			GetUnreadCountFn: func(_ context.Context, gotConvID, gotReaderID uuid.UUID) (int64, error) {
				assert.Equal(t, convID, gotConvID)
				assert.Equal(t, readerID, gotReaderID)
				return 5, nil
			},
		}

		count, err := newMessageService(repo, cache, convs).GetUnreadCount(context.Background(), convID, readerID)
		require.NoError(t, err)
		assert.Equal(t, int64(5), count)
	})

	t.Run("cache error is returned as internal error", func(t *testing.T) {
		t.Parallel()

		convs := &mocks.FakeConversationAccessor{
			GetConversationFn: func(_ context.Context, _, _ uuid.UUID) (*aggregate.Conversation, error) {
				return validConversationAggregate(uuid.New(), uuid.New()), nil
			},
		}
		cache := &mocks.FakeMessageCache{
			GetUnreadCountFn: func(_ context.Context, _, _ uuid.UUID) (int64, error) {
				return 0, errors.New("redis down")
			},
		}

		_, err := newMessageService(&mocks.FakeMessageRepo{}, cache, convs).
			GetUnreadCount(context.Background(), uuid.New(), uuid.New())
		require.Error(t, err)

		var appErr *apperrs.AppError
		require.ErrorAs(t, err, &appErr)
		assert.ErrorIs(t, appErr.Err, apperrs.ErrorInternal)
		assert.True(t, strings.Contains(appErr.Message, "failed to read unread count from cache"))
	})
}
