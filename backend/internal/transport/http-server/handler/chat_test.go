package handler_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler/mocks"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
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

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		convSvc, msgSvc := newChatMocks(t)
		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodPost, "/chat/conversations", `{"recipient_id":"`+uuid.New().String()+`"}`)

		require.NoError(t, h.CreateConversation(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}

func TestChatHandler_GetInbox_ServiceError(t *testing.T) {
	t.Parallel()

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()

		convSvc, msgSvc := newChatMocks(t)
		convSvc.EXPECT().
			GetInbox(gomock.Any(), userID, gomock.Any(), gomock.Any()).
			Return(nil, apperrs.ErrInternal("db", nil))

		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/chat/inbox", "")
		withAuth(c, userID, "normal_user")

		require.NoError(t, h.GetInbox(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestChatHandler_GetConversation_Extra(t *testing.T) {
	t.Parallel()

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		convSvc, msgSvc := newChatMocks(t)
		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		convID := uuid.New()
		c, rec := jsonCtx(e, http.MethodGet, "/chat/conversations/"+convID.String(), "")
		c.SetParamNames("conversation_id")
		c.SetParamValues(convID.String())

		require.NoError(t, h.GetConversation(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("GetMessages error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		otherUserID := uuid.New()
		conv := validHandlerConversation(userID, otherUserID)
		convID := conv.ID.UUID()

		convSvc, msgSvc := newChatMocks(t)
		convSvc.EXPECT().GetConversation(gomock.Any(), convID, userID).Return(conv, nil)
		msgSvc.EXPECT().
			GetMessages(gomock.Any(), convID, userID, gomock.Any(), gomock.Any()).
			Return(nil, apperrs.ErrInternal("db", nil))

		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodGet, "/chat/conversations/"+convID.String(), "")
		withAuth(c, userID, "normal_user")
		c.SetParamNames("conversation_id")
		c.SetParamValues(convID.String())

		require.NoError(t, h.GetConversation(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestChatHandler_DeleteConversationForAll(t *testing.T) {
	t.Parallel()

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		convSvc, msgSvc := newChatMocks(t)
		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		convID := uuid.New()
		c, rec := jsonCtx(e, http.MethodDelete, "/chat/conversations/"+convID.String(), "")
		c.SetParamNames("conversation_id")
		c.SetParamValues(convID.String())

		require.NoError(t, h.DeleteConversationForAll(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("invalid conversation_id returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		convSvc, msgSvc := newChatMocks(t)
		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/chat/conversations/not-a-uuid", "")
		withAuth(c, uuid.New(), "normal_user")
		c.SetParamNames("conversation_id")
		c.SetParamValues("not-a-uuid")

		require.NoError(t, h.DeleteConversationForAll(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("admin can delete without ownership check returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		adminID := uuid.New()
		convID := uuid.New()

		convSvc, msgSvc := newChatMocks(t)
		convSvc.EXPECT().DeleteConversation(gomock.Any(), convID).Return(nil)

		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/chat/conversations/"+convID.String(), "")
		withAuth(c, adminID, string(entity.AdminRole))
		c.SetParamNames("conversation_id")
		c.SetParamValues(convID.String())

		require.NoError(t, h.DeleteConversationForAll(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("non-admin checks ownership and service_error returns 404", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		convID := uuid.New()

		convSvc, msgSvc := newChatMocks(t)
		convSvc.EXPECT().
			GetConversation(gomock.Any(), convID, userID).
			Return(nil, apperrs.ErrConversationNotFound("not found"))

		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/chat/conversations/"+convID.String(), "")
		withAuth(c, userID, "normal_user")
		c.SetParamNames("conversation_id")
		c.SetParamValues(convID.String())

		require.NoError(t, h.DeleteConversationForAll(c))
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("non-admin deletes own conversation returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		otherUserID := uuid.New()
		conv := validHandlerConversation(userID, otherUserID)
		convID := conv.ID.UUID()

		convSvc, msgSvc := newChatMocks(t)
		convSvc.EXPECT().GetConversation(gomock.Any(), convID, userID).Return(conv, nil)
		convSvc.EXPECT().DeleteConversation(gomock.Any(), convID).Return(nil)

		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/chat/conversations/"+convID.String(), "")
		withAuth(c, userID, "normal_user")
		c.SetParamNames("conversation_id")
		c.SetParamValues(convID.String())

		require.NoError(t, h.DeleteConversationForAll(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("delete fails with 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		adminID := uuid.New()
		convID := uuid.New()

		convSvc, msgSvc := newChatMocks(t)
		convSvc.EXPECT().DeleteConversation(gomock.Any(), convID).Return(apperrs.ErrInternal("db err", nil))

		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/chat/conversations/"+convID.String(), "")
		withAuth(c, adminID, string(entity.AdminRole))
		c.SetParamNames("conversation_id")
		c.SetParamValues(convID.String())

		require.NoError(t, h.DeleteConversationForAll(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestChatHandler_DeleteConversationForMe(t *testing.T) {
	t.Parallel()

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		convSvc, msgSvc := newChatMocks(t)
		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		convID := uuid.New()
		c, rec := jsonCtx(e, http.MethodDelete, "/chat/conversations/"+convID.String()+"/me", "")
		c.SetParamNames("conversation_id")
		c.SetParamValues(convID.String())

		require.NoError(t, h.DeleteConversationForMe(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("invalid conversation_id returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		convSvc, msgSvc := newChatMocks(t)
		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/chat/conversations/not-a-uuid/me", "")
		withAuth(c, uuid.New(), "normal_user")
		c.SetParamNames("conversation_id")
		c.SetParamValues("not-a-uuid")

		require.NoError(t, h.DeleteConversationForMe(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		convID := uuid.New()

		convSvc, msgSvc := newChatMocks(t)
		convSvc.EXPECT().DeleteConversationForUser(gomock.Any(), convID, userID).Return(nil)

		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/chat/conversations/"+convID.String()+"/me", "")
		withAuth(c, userID, "normal_user")
		c.SetParamNames("conversation_id")
		c.SetParamValues(convID.String())

		require.NoError(t, h.DeleteConversationForMe(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("service error returns 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		convID := uuid.New()

		convSvc, msgSvc := newChatMocks(t)
		convSvc.EXPECT().
			DeleteConversationForUser(gomock.Any(), convID, userID).
			Return(apperrs.ErrInternal("db", nil))

		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/chat/conversations/"+convID.String()+"/me", "")
		withAuth(c, userID, "normal_user")
		c.SetParamNames("conversation_id")
		c.SetParamValues(convID.String())

		require.NoError(t, h.DeleteConversationForMe(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestChatHandler_DeleteMessage(t *testing.T) {
	t.Parallel()

	t.Run("missing auth returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		convSvc, msgSvc := newChatMocks(t)
		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		msgID := uuid.New()
		c, rec := jsonCtx(e, http.MethodDelete, "/chat/messages/"+msgID.String(), "")
		c.SetParamNames("message_id")
		c.SetParamValues(msgID.String())

		require.NoError(t, h.DeleteMessage(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("invalid message_id returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		convSvc, msgSvc := newChatMocks(t)
		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/chat/messages/not-a-uuid", "")
		withAuth(c, uuid.New(), "normal_user")
		c.SetParamNames("message_id")
		c.SetParamValues("not-a-uuid")

		require.NoError(t, h.DeleteMessage(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		msgID := uuid.New()

		convSvc, msgSvc := newChatMocks(t)
		msgSvc.EXPECT().DeleteMessage(gomock.Any(), msgID, userID).Return(nil)

		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/chat/messages/"+msgID.String(), "")
		withAuth(c, userID, "normal_user")
		c.SetParamNames("message_id")
		c.SetParamValues(msgID.String())

		require.NoError(t, h.DeleteMessage(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("service error returns 403", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		msgID := uuid.New()

		convSvc, msgSvc := newChatMocks(t)
		msgSvc.EXPECT().
			DeleteMessage(gomock.Any(), msgID, userID).
			Return(apperrs.ErrNotMessageSender("not sender"))

		h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
		c, rec := jsonCtx(e, http.MethodDelete, "/chat/messages/"+msgID.String(), "")
		withAuth(c, userID, "normal_user")
		c.SetParamNames("message_id")
		c.SetParamValues(msgID.String())

		require.NoError(t, h.DeleteMessage(c))
		assert.Equal(t, http.StatusForbidden, rec.Code)
	})
}


// ---------------------------------------------------------------------------
// CHAT – validate error path (chat.go:72)
// ---------------------------------------------------------------------------

func TestChatHandler_GetInbox_ValidateError(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	convSvc, msgSvc := newChatMocks(t)
	h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
	req := httptest.NewRequest(http.MethodGet, "/chat/inbox", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	withAuth(c, uuid.New(), "normal_user")
	require.NoError(t, h.GetInbox(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}


// ---------------------------------------------------------------------------
// CHAT – bind error paths
// ---------------------------------------------------------------------------

func TestChatHandler_DeleteConversationForAll_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	convSvc, msgSvc := newChatMocks(t)
	h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
	convID := uuid.New()
	c, rec := jsonCtxWithEcho(e, http.MethodDelete, "/chat/conversations/"+convID.String(), "")
	withAuth(c, uuid.New(), "normal_user")
	require.NoError(t, h.DeleteConversationForAll(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestChatHandler_DeleteConversationForMe_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	convSvc, msgSvc := newChatMocks(t)
	h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
	convID := uuid.New()
	c, rec := jsonCtxWithEcho(e, http.MethodDelete, "/chat/conversations/"+convID.String()+"/me", "")
	withAuth(c, uuid.New(), "normal_user")
	require.NoError(t, h.DeleteConversationForMe(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestChatHandler_DeleteMessage_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	convSvc, msgSvc := newChatMocks(t)
	h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodDelete, "/chat/messages/"+uuid.New().String(), "")
	withAuth(c, uuid.New(), "normal_user")
	require.NoError(t, h.DeleteMessage(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestChatHandler_SendMessage_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	convSvc, msgSvc := newChatMocks(t)
	h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/chat/conversations/"+uuid.New().String()+"/messages", `{broken`)
	withAuth(c, uuid.New(), "normal_user")
	require.NoError(t, h.SendMessage(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestChatHandler_CreateConversation_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	convSvc, msgSvc := newChatMocks(t)
	h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/chat/conversations", `{broken`)
	withAuth(c, uuid.New(), "normal_user")
	require.NoError(t, h.CreateConversation(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestChatHandler_GetInbox_BindError(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	convSvc, msgSvc := newChatMocks(t)
	h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
	req := httptest.NewRequest(http.MethodGet, "/chat/inbox?limit=not-a-number", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	withAuth(c, uuid.New(), "normal_user")
	require.NoError(t, h.GetInbox(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// GetConversation – bind error with ?limit=not-a-number
func TestChatHandler_GetConversation_BindError(t *testing.T) {
	t.Parallel()
	e := echoNoValidator()
	convSvc, msgSvc := newChatMocks(t)
	h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
	convID := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/chat/conversations/"+convID.String()+"?limit=not-a-number", nil)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	withAuth(c, uuid.New(), "normal_user")
	c.SetParamNames("conversation_id")
	c.SetParamValues(convID.String())
	require.NoError(t, h.GetConversation(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// chat.go CreateConversation uuid.Parse error (noopValidator)
func TestChatHandler_CreateConversation_InvalidRecipientID(t *testing.T) {
	t.Parallel()
	e := echoWithNoopValidator()
	convSvc, msgSvc := newChatMocks(t)
	h := handler.NewChatHandler(convSvc, msgSvc, zap.NewNop())
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/chat/conversations", `{"recipient_id":"bad-uuid"}`)
	withAuth(c, uuid.New(), "normal_user")
	require.NoError(t, h.CreateConversation(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}