package handler

import (
	"net/http"
	"testing"
	"time"

	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/mocks/handler"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func newConversationFixture(conversationID, userID, otherUserID uuid.UUID) *aggregate.Conversation {
	return &aggregate.Conversation{
		ID:        entity.ConversationID(conversationID),
		User1ID:   entity.UserID(userID),
		User2ID:   entity.UserID(otherUserID),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func TestChatHandlerServiceErrors(t *testing.T) {
	t.Parallel()
	userID := uuid.New()
	otherUserID := uuid.New()
	conversationID := uuid.New()
	messageID := uuid.New()
	serviceErr := apperrs.ErrInvalidInput("chat service failed", nil)
	testCases := []struct {
		name       string
		method     string
		target     string
		body       string
		paramName  string
		paramValue string
		run        func(*ChatHandler, echo.Context) error
		setup      func(*handlermocks.MockConversationService, *handlermocks.MockMessageService)
	}{
		{
			name:   "get inbox",
			method: http.MethodGet,
			target: "/chat/inbox",
			run:    (*ChatHandler).GetInbox,
			setup: func(convSvc *handlermocks.MockConversationService, _ *handlermocks.MockMessageService) {
				convSvc.EXPECT().GetInbox(gomock.Any(), userID, uint64(0), uint64(0)).Return(nil, serviceErr)
			},
		},
		{
			name:       "get conversation conversation error",
			method:     http.MethodGet,
			target:     "/chat/conversations/" + conversationID.String(),
			paramName:  "conversation_id",
			paramValue: conversationID.String(),
			run:        (*ChatHandler).GetConversation,
			setup: func(convSvc *handlermocks.MockConversationService, _ *handlermocks.MockMessageService) {
				convSvc.EXPECT().GetConversation(gomock.Any(), conversationID, userID).Return(nil, serviceErr)
			},
		},
		{
			name:       "send message",
			method:     http.MethodPost,
			target:     "/chat/conversations/" + conversationID.String() + "/messages",
			body:       `{"content":"hello"}`,
			paramName:  "conversation_id",
			paramValue: conversationID.String(),
			run:        (*ChatHandler).SendMessage,
			setup: func(_ *handlermocks.MockConversationService, msgSvc *handlermocks.MockMessageService) {
				msgSvc.EXPECT().SendMessage(gomock.Any(), conversationID, userID, "hello").Return(nil, serviceErr)
			},
		},
		{
			name:   "create conversation",
			method: http.MethodPost,
			target: "/chat/conversations",
			body:   `{"recipient_id":"` + otherUserID.String() + `"}`,
			run:    (*ChatHandler).CreateConversation,
			setup: func(convSvc *handlermocks.MockConversationService, _ *handlermocks.MockMessageService) {
				convSvc.EXPECT().GetOrCreate(gomock.Any(), userID, otherUserID).Return(nil, serviceErr)
			},
		},
		{
			name:       "delete for all",
			method:     http.MethodDelete,
			target:     "/chat/conversations/" + conversationID.String(),
			paramName:  "conversation_id",
			paramValue: conversationID.String(),
			run:        (*ChatHandler).DeleteConversationForAll,
			setup: func(convSvc *handlermocks.MockConversationService, _ *handlermocks.MockMessageService) {
				convSvc.EXPECT().GetConversation(gomock.Any(), conversationID, userID).Return(nil, serviceErr)
			},
		},
		{
			name:       "delete for me",
			method:     http.MethodDelete,
			target:     "/chat/conversations/" + conversationID.String() + "/me",
			paramName:  "conversation_id",
			paramValue: conversationID.String(),
			run:        (*ChatHandler).DeleteConversationForMe,
			setup: func(convSvc *handlermocks.MockConversationService, _ *handlermocks.MockMessageService) {
				convSvc.EXPECT().DeleteConversationForUser(gomock.Any(), conversationID, userID).Return(serviceErr)
			},
		},
		{
			name:       "delete message",
			method:     http.MethodDelete,
			target:     "/chat/messages/" + messageID.String(),
			paramName:  "message_id",
			paramValue: messageID.String(),
			run:        (*ChatHandler).DeleteMessage,
			setup: func(_ *handlermocks.MockConversationService, msgSvc *handlermocks.MockMessageService) {
				msgSvc.EXPECT().DeleteMessage(gomock.Any(), messageID, userID).Return(serviceErr)
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			convSvc := handlermocks.NewMockConversationService(ctrl)
			msgSvc := handlermocks.NewMockMessageService(ctrl)
			testCase.setup(convSvc, msgSvc)
			_, c, rec := newJSONContext(t, testCase.method, testCase.target, testCase.body)
			if testCase.paramName != "" {
				setPathParam(c, testCase.paramName, testCase.paramValue)
			}
			withUser(c, userID, string(entity.UserRoleRegular))
			h := NewChatHandler(convSvc, msgSvc, nil, zap.NewNop())
			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
			}
		})
	}
}

func newMessageFixture(t *testing.T, conversationID, senderID uuid.UUID, content string) *aggregate.Message {
	t.Helper()
	msg, err := aggregate.NewMessage(entity.ConversationID(conversationID), entity.UserID(senderID), content)
	if err != nil {
		t.Fatalf("create message fixture: %v", err)
	}
	return msg
}

func TestChatHandlerUnauthorized(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name string
		run  func(*ChatHandler, echo.Context) error
	}{
		{name: "get inbox", run: (*ChatHandler).GetInbox},
		{name: "get conversation", run: (*ChatHandler).GetConversation},
		{name: "send message", run: (*ChatHandler).SendMessage},
		{name: "create conversation", run: (*ChatHandler).CreateConversation},
		{name: "delete conversation for all", run: (*ChatHandler).DeleteConversationForAll},
		{name: "delete conversation for me", run: (*ChatHandler).DeleteConversationForMe},
		{name: "delete message", run: (*ChatHandler).DeleteMessage},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			convSvc := handlermocks.NewMockConversationService(ctrl)
			msgSvc := handlermocks.NewMockMessageService(ctrl)
			_, c, rec := newJSONContext(t, http.MethodGet, "/chat", "")
			h := NewChatHandler(convSvc, msgSvc, nil, zap.NewNop())
			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d body=%s", http.StatusUnauthorized, rec.Code, rec.Body.String())
			}
			got := decodeResponse(t, rec)
			if got.Message != "missing authentication" {
				t.Fatalf("expected missing authentication, got %q", got.Message)
			}
		})
	}
}

func TestChatHandlerSuccess(t *testing.T) {
	t.Parallel()
	userID := uuid.New()
	otherUserID := uuid.New()
	conversationID := uuid.New()
	messageID := uuid.New()
	conv := newConversationFixture(conversationID, userID, otherUserID)
	msg := newMessageFixture(t, conversationID, userID, "hello")
	msg.ID = entity.MessageID(messageID)

	testCases := []struct {
		name       string
		method     string
		target     string
		body       string
		paramName  string
		paramValue string
		run        func(*ChatHandler, echo.Context) error
		setup      func(*handlermocks.MockConversationService, *handlermocks.MockMessageService)
		wantStatus int
		wantMsg    string
	}{
		{
			name:   "get inbox",
			method: http.MethodGet,
			target: "/chat/inbox",
			run:    (*ChatHandler).GetInbox,
			setup: func(convSvc *handlermocks.MockConversationService, _ *handlermocks.MockMessageService) {
				convSvc.EXPECT().
					GetInbox(gomock.Any(), userID, uint64(0), uint64(0)).
					Return([]*aggregate.Conversation{conv}, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "inbox fetched",
		},
		{
			name:       "get conversation",
			method:     http.MethodGet,
			target:     "/chat/conversations/" + conversationID.String(),
			paramName:  "conversation_id",
			paramValue: conversationID.String(),
			run:        (*ChatHandler).GetConversation,
			setup: func(convSvc *handlermocks.MockConversationService, msgSvc *handlermocks.MockMessageService) {
				convSvc.EXPECT().
					GetConversation(gomock.Any(), conversationID, userID).
					Return(conv, nil)
				msgSvc.EXPECT().
					GetMessages(gomock.Any(), conversationID, userID, uint64(0), uint64(0)).
					Return([]*aggregate.Message{msg}, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "conversation fetched",
		},
		{
			name:       "send message",
			method:     http.MethodPost,
			target:     "/chat/conversations/" + conversationID.String() + "/messages",
			body:       `{"content":"hello"}`,
			paramName:  "conversation_id",
			paramValue: conversationID.String(),
			run:        (*ChatHandler).SendMessage,
			setup: func(_ *handlermocks.MockConversationService, msgSvc *handlermocks.MockMessageService) {
				msgSvc.EXPECT().
					SendMessage(gomock.Any(), conversationID, userID, "hello").
					Return(msg, nil)
			},
			wantStatus: http.StatusCreated,
			wantMsg:    "message sent",
		},
		{
			name:   "create conversation",
			method: http.MethodPost,
			target: "/chat/conversations",
			body:   `{"recipient_id":"` + otherUserID.String() + `"}`,
			run:    (*ChatHandler).CreateConversation,
			setup: func(convSvc *handlermocks.MockConversationService, _ *handlermocks.MockMessageService) {
				convSvc.EXPECT().
					GetOrCreate(gomock.Any(), userID, otherUserID).
					Return(conv, nil)
			},
			wantStatus: http.StatusCreated,
			wantMsg:    "conversation ready",
		},
		{
			name:       "delete conversation for all as regular",
			method:     http.MethodDelete,
			target:     "/chat/conversations/" + conversationID.String(),
			paramName:  "conversation_id",
			paramValue: conversationID.String(),
			run:        (*ChatHandler).DeleteConversationForAll,
			setup: func(convSvc *handlermocks.MockConversationService, _ *handlermocks.MockMessageService) {
				convSvc.EXPECT().
					GetConversation(gomock.Any(), conversationID, userID).
					Return(conv, nil)
				convSvc.EXPECT().
					DeleteConversation(gomock.Any(), conversationID).
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "conversation deleted",
		},
		{
			name:       "delete conversation for me",
			method:     http.MethodDelete,
			target:     "/chat/conversations/" + conversationID.String() + "/me",
			paramName:  "conversation_id",
			paramValue: conversationID.String(),
			run:        (*ChatHandler).DeleteConversationForMe,
			setup: func(convSvc *handlermocks.MockConversationService, _ *handlermocks.MockMessageService) {
				convSvc.EXPECT().
					DeleteConversationForUser(gomock.Any(), conversationID, userID).
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "conversation deleted for you",
		},
		{
			name:       "delete message",
			method:     http.MethodDelete,
			target:     "/chat/messages/" + messageID.String(),
			paramName:  "message_id",
			paramValue: messageID.String(),
			run:        (*ChatHandler).DeleteMessage,
			setup: func(_ *handlermocks.MockConversationService, msgSvc *handlermocks.MockMessageService) {
				msgSvc.EXPECT().
					DeleteMessage(gomock.Any(), messageID, userID).
					Return(nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "message deleted",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			convSvc := handlermocks.NewMockConversationService(ctrl)
			msgSvc := handlermocks.NewMockMessageService(ctrl)
			testCase.setup(convSvc, msgSvc)
			_, c, rec := newJSONContext(t, testCase.method, testCase.target, testCase.body)
			if testCase.paramName != "" {
				setPathParam(c, testCase.paramName, testCase.paramValue)
			}
			withUser(c, userID, string(entity.UserRoleRegular))
			h := NewChatHandler(convSvc, msgSvc, nil, zap.NewNop())
			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			got := decodeResponse(t, rec)
			if got.Message != testCase.wantMsg {
				t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
			}
		})
	}
}

func TestChatHandlerValidationErrors(t *testing.T) {
	t.Parallel()
	userID := uuid.New()
	testCases := []struct {
		name       string
		method     string
		target     string
		body       string
		paramName  string
		paramValue string
		run        func(*ChatHandler, echo.Context) error
	}{
		{name: "get conversation invalid id", method: http.MethodGet, target: "/chat/conversations/bad", paramName: "conversation_id", paramValue: "bad", run: (*ChatHandler).GetConversation},
		{name: "send message invalid body", method: http.MethodPost, target: "/chat/conversations/bad/messages", body: `{}`, paramName: "conversation_id", paramValue: "bad", run: (*ChatHandler).SendMessage},
		{name: "create conversation invalid body", method: http.MethodPost, target: "/chat/conversations", body: `{}`, run: (*ChatHandler).CreateConversation},
		{name: "delete all invalid id", method: http.MethodDelete, target: "/chat/conversations/bad", paramName: "conversation_id", paramValue: "bad", run: (*ChatHandler).DeleteConversationForAll},
		{name: "delete mine invalid id", method: http.MethodDelete, target: "/chat/conversations/bad/me", paramName: "conversation_id", paramValue: "bad", run: (*ChatHandler).DeleteConversationForMe},
		{name: "delete message invalid id", method: http.MethodDelete, target: "/chat/messages/bad", paramName: "message_id", paramValue: "bad", run: (*ChatHandler).DeleteMessage},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			convSvc := handlermocks.NewMockConversationService(ctrl)
			msgSvc := handlermocks.NewMockMessageService(ctrl)
			_, c, rec := newJSONContext(t, testCase.method, testCase.target, testCase.body)
			if testCase.paramName != "" {
				setPathParam(c, testCase.paramName, testCase.paramValue)
			}
			withUser(c, userID, string(entity.UserRoleRegular))
			h := NewChatHandler(convSvc, msgSvc, nil, zap.NewNop())
			if err := testCase.run(h, c); err != nil {
				t.Fatalf("handler run: %v", err)
			}
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
			}
		})
	}
}
