package handler_test

import (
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
	"go.uber.org/mock/gomock"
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

func newChatMocks(t *testing.T) (*mocks.MockConversationService, *mocks.MockMessageService) {
	t.Helper()
	ctrl := gomock.NewController(t)
	return mocks.NewMockConversationService(ctrl), mocks.NewMockMessageService(ctrl)
}

func TestChatHandler_GetInbox(t *testing.T) {
	t.Parallel()

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		convSvc, msgSvc := newChatMocks(t)
		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/chat/inbox", "")

		require.NoError(t, h.GetInbox(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		conversations := []*aggregate.Conversation{validHandlerConversation(userID, uuid.New())}

		convSvc, msgSvc := newChatMocks(t)
		convSvc.EXPECT().
			GetInbox(gomock.Any(), userID, uint64(10), uint64(5)).
			Return(conversations, nil)

		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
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
		convSvc, msgSvc := newChatMocks(t)
		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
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
		convID := conv.ID.UUID()
		messages := []*aggregate.Message{validHandlerMessage(t, convID, userID, "hello")}

		convSvc, msgSvc := newChatMocks(t)
		convSvc.EXPECT().GetConversation(gomock.Any(), convID, userID).Return(conv, nil)
		msgSvc.EXPECT().
			GetMessages(gomock.Any(), convID, userID, uint64(15), uint64(3)).
			Return(messages, nil)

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

		convSvc, msgSvc := newChatMocks(t)
		convSvc.EXPECT().
			GetConversation(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, apperrs.ErrConversationNotFound("conversation not found"))

		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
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
		convSvc, msgSvc := newChatMocks(t)
		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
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
		convSvc, msgSvc := newChatMocks(t)
		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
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

		convSvc, msgSvc := newChatMocks(t)
		msgSvc.EXPECT().
			SendMessage(gomock.Any(), convID, senderID, "hello").
			Return(expected, nil)

		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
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

		convSvc, msgSvc := newChatMocks(t)
		msgSvc.EXPECT().
			SendMessage(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, apperrs.ErrNotParticipant("not allowed"))

		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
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
		convSvc, msgSvc := newChatMocks(t)
		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/chat/conversations", `{}`)
		withAuth(c, uuid.New(), "normal_user")

		require.NoError(t, h.CreateConversation(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("invalid recipient id returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		convSvc, msgSvc := newChatMocks(t)
		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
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

		convSvc, msgSvc := newChatMocks(t)
		convSvc.EXPECT().
			GetOrCreate(gomock.Any(), userID, recipientID).
			Return(expected, nil)

		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/chat/conversations", `{"recipient_id":"`+recipientID.String()+`"}`)
		withAuth(c, userID, "normal_user")

		require.NoError(t, h.CreateConversation(c))
		assert.Equal(t, http.StatusCreated, rec.Code)
	})

	t.Run("self conversation error returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		convSvc, msgSvc := newChatMocks(t)
		convSvc.EXPECT().
			GetOrCreate(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, apperrs.ErrSelfConversation("cannot start a conversation with yourself"))

		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/chat/conversations", `{"recipient_id":"`+uuid.New().String()+`"}`)
		withAuth(c, userID, "normal_user")

		require.NoError(t, h.CreateConversation(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}
