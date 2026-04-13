package handler_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func validHandlerConversation(user1ID, user2ID uuid.UUID) *aggregate.Conversation {
	return &aggregate.Conversation{
		ID:        entity.NewConversationID(),
		User1ID:   entity.UserID(user1ID),
		User2ID:   entity.UserID(user2ID),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func validHandlerMessage(t *testing.T, convID, senderID uuid.UUID, content string) *aggregate.Message {
	t.Helper()

	msg, err := aggregate.NewMessage(entity.ConversationID(convID), entity.UserID(senderID), content)
	require.NoError(t, err)

	return msg
}

func TestChatHandler_HandleWS(t *testing.T) {
	t.Parallel()

	e := newTestEcho(t)
	h := handler.NewChatHandler(&mocks.FakeConversationService{}, &mocks.FakeMessageService{}, zap.NewNop())
	c, rec := jsonCtx(e, http.MethodGet, "/chat/ws", "")

	require.NoError(t, h.HandleWS(c))
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestChatHandler_GetInbox(t *testing.T) {
	t.Parallel()

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		h := handler.NewChatHandler(&mocks.FakeConversationService{}, &mocks.FakeMessageService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/chat/inbox", "")

		require.NoError(t, h.GetInbox(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()

		e := newTestEcho(t)
		userID := uuid.New()
		conversations := []*aggregate.Conversation{validHandlerConversation(userID, uuid.New())}

		convSvc := &mocks.FakeConversationService{
			GetInboxFn: func(_ context.Context, gotUserID uuid.UUID, limit, offset uint64) ([]*aggregate.Conversation, error) {
				assert.Equal(t, userID, gotUserID)
				assert.Equal(t, uint64(10), limit)
				assert.Equal(t, uint64(5), offset)
				return conversations, nil
			},
		}

		h := handler.NewChatHandler(convSvc, &mocks.FakeMessageService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/chat/inbox?limit=10&offset=5", "")
		withAuth(c, userID, "normal_user")

		require.NoError(t, h.GetInbox(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}

func TestChatHandler_GetConversation(t *testing.T) {
	t.Parallel()

	t.Run("invalid conversation id returns 400", func(t *testing.T) {
		t.Parallel()

		e := newTestEcho(t)
		h := handler.NewChatHandler(&mocks.FakeConversationService{}, &mocks.FakeMessageService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/chat/conversations/bad", "")
		withAuth(c, uuid.New(), "normal_user")
		c.SetParamNames("conversation_id")
		c.SetParamValues("not-a-uuid")

		require.NoError(t, h.GetConversation(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()

		e := newTestEcho(t)
		userID := uuid.New()
		otherUserID := uuid.New()
		conv := validHandlerConversation(userID, otherUserID)
		messages := []*aggregate.Message{validHandlerMessage(t, conv.ID.UUID(), userID, "hello")}

		convSvc := &mocks.FakeConversationService{
			GetConversationFn: func(_ context.Context, convID, requesterID uuid.UUID) (*aggregate.Conversation, error) {
				assert.Equal(t, conv.ID.UUID(), convID)
				assert.Equal(t, userID, requesterID)
				return conv, nil
			},
		}
		msgSvc := &mocks.FakeMessageService{
			GetMessagesFn: func(_ context.Context, convID, requesterID uuid.UUID, limit, offset uint64) ([]*aggregate.Message, error) {
				assert.Equal(t, conv.ID.UUID(), convID)
				assert.Equal(t, userID, requesterID)
				assert.Equal(t, uint64(15), limit)
				assert.Equal(t, uint64(3), offset)
				return messages, nil
			},
		}

		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/chat/conversations/"+conv.ID.String()+"?limit=15&offset=3", "")
		withAuth(c, userID, "normal_user")
		c.SetParamNames("conversation_id")
		c.SetParamValues(conv.ID.String())

		require.NoError(t, h.GetConversation(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("service not found error returns 404", func(t *testing.T) {
		t.Parallel()

		e := newTestEcho(t)
		convID := uuid.New()

		convSvc := &mocks.FakeConversationService{
			GetConversationFn: func(_ context.Context, _, _ uuid.UUID) (*aggregate.Conversation, error) {
				return nil, apperrs.ErrConversationNotFound("conversation not found")
			},
		}

		h := handler.NewChatHandler(convSvc, &mocks.FakeMessageService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/chat/conversations/"+convID.String(), "")
		withAuth(c, uuid.New(), "normal_user")
		c.SetParamNames("conversation_id")
		c.SetParamValues(convID.String())

		require.NoError(t, h.GetConversation(c))
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestChatHandler_SendMessage(t *testing.T) {
	t.Parallel()

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()

		e := newTestEcho(t)
		h := handler.NewChatHandler(&mocks.FakeConversationService{}, &mocks.FakeMessageService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/chat/conversations/"+uuid.New().String()+"/messages", `{"content":"hello"}`)
		c.SetParamNames("conversation_id")
		c.SetParamValues(uuid.New().String())

		require.NoError(t, h.SendMessage(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("validation failure returns 400", func(t *testing.T) {
		t.Parallel()

		e := newValidatingEcho(t)
		convID := uuid.New()
		h := handler.NewChatHandler(&mocks.FakeConversationService{}, &mocks.FakeMessageService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/chat/conversations/"+convID.String()+"/messages", `{}`)
		withAuth(c, uuid.New(), "normal_user")
		c.SetParamNames("conversation_id")
		c.SetParamValues(convID.String())

		require.NoError(t, h.SendMessage(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 201", func(t *testing.T) {
		t.Parallel()

		e := newTestEcho(t)
		convID := uuid.New()
		senderID := uuid.New()
		expected := validHandlerMessage(t, convID, senderID, "hello")

		msgSvc := &mocks.FakeMessageService{
			SendMessageFn: func(_ context.Context, gotConvID, gotSenderID uuid.UUID, content string) (*aggregate.Message, error) {
				assert.Equal(t, convID, gotConvID)
				assert.Equal(t, senderID, gotSenderID)
				assert.Equal(t, "hello", content)
				return expected, nil
			},
		}

		h := handler.NewChatHandler(&mocks.FakeConversationService{}, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/chat/conversations/"+convID.String()+"/messages", `{"content":"hello"}`)
		withAuth(c, senderID, "normal_user")
		c.SetParamNames("conversation_id")
		c.SetParamValues(convID.String())

		require.NoError(t, h.SendMessage(c))
		assert.Equal(t, http.StatusCreated, rec.Code)
	})

	t.Run("service forbidden error returns 403", func(t *testing.T) {
		t.Parallel()

		e := newTestEcho(t)
		convID := uuid.New()

		msgSvc := &mocks.FakeMessageService{
			SendMessageFn: func(_ context.Context, _, _ uuid.UUID, _ string) (*aggregate.Message, error) {
				return nil, apperrs.ErrNotParticipant("not allowed")
			},
		}

		h := handler.NewChatHandler(&mocks.FakeConversationService{}, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/chat/conversations/"+convID.String()+"/messages", `{"content":"hello"}`)
		withAuth(c, uuid.New(), "normal_user")
		c.SetParamNames("conversation_id")
		c.SetParamValues(convID.String())

		require.NoError(t, h.SendMessage(c))
		assert.Equal(t, http.StatusForbidden, rec.Code)
	})
}

func TestChatHandler_CreateConversation(t *testing.T) {
	t.Parallel()

	t.Run("validation failure returns 400", func(t *testing.T) {
		t.Parallel()

		e := newValidatingEcho(t)
		h := handler.NewChatHandler(&mocks.FakeConversationService{}, &mocks.FakeMessageService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/chat/conversations", `{}`)
		withAuth(c, uuid.New(), "normal_user")

		require.NoError(t, h.CreateConversation(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("invalid recipient id returns 400", func(t *testing.T) {
		t.Parallel()

		e := newTestEcho(t)
		h := handler.NewChatHandler(&mocks.FakeConversationService{}, &mocks.FakeMessageService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/chat/conversations", `{"recipient_id":"bad-id"}`)
		withAuth(c, uuid.New(), "normal_user")

		require.NoError(t, h.CreateConversation(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 201", func(t *testing.T) {
		t.Parallel()

		e := newTestEcho(t)
		userID := uuid.New()
		recipientID := uuid.New()
		expected := validHandlerConversation(userID, recipientID)

		convSvc := &mocks.FakeConversationService{
			GetOrCreateFn: func(_ context.Context, senderID, gotRecipientID uuid.UUID) (*aggregate.Conversation, error) {
				assert.Equal(t, userID, senderID)
				assert.Equal(t, recipientID, gotRecipientID)
				return expected, nil
			},
		}

		h := handler.NewChatHandler(convSvc, &mocks.FakeMessageService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/chat/conversations", `{"recipient_id":"`+recipientID.String()+`"}`)
		withAuth(c, userID, "normal_user")

		require.NoError(t, h.CreateConversation(c))
		assert.Equal(t, http.StatusCreated, rec.Code)
	})

	t.Run("self conversation error returns 400", func(t *testing.T) {
		t.Parallel()

		e := newTestEcho(t)
		userID := uuid.New()

		convSvc := &mocks.FakeConversationService{
			GetOrCreateFn: func(_ context.Context, _, _ uuid.UUID) (*aggregate.Conversation, error) {
				return nil, apperrs.ErrSelfConversation("cannot start a conversation with yourself")
			},
		}

		h := handler.NewChatHandler(convSvc, &mocks.FakeMessageService{}, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/chat/conversations", `{"recipient_id":"`+uuid.New().String()+`"}`)
		withAuth(c, userID, "normal_user")

		require.NoError(t, h.CreateConversation(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}
