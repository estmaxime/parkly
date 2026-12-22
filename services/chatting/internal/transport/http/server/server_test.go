package server_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/httpserver"
	"github.com/estmaxime/parkly/services/shared/httpserver/httpservertest"

	"github.com/estmaxime/parkly/services/chatting/api"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/entity"
	"github.com/estmaxime/parkly/services/chatting/internal/service/dto"
	"github.com/estmaxime/parkly/services/chatting/internal/service/errs"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/http/handler"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/http/oapi"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/http/server"
	handlermocks "github.com/estmaxime/parkly/services/chatting/mocks/handler"
)

// keys signs and verifies the access tokens of a test.
type keys struct {
	signer   *auth.Signer
	verifier *auth.Verifier
}

func newKeys(t *testing.T) keys {
	t.Helper()

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	signer, err := auth.NewSigner("k1", priv, "parkly", time.Hour)
	if err != nil {
		t.Fatalf("NewSigner: %v", err)
	}

	verifier, err := auth.NewVerifier("parkly", map[string]ed25519.PublicKey{"k1": pub})
	if err != nil {
		t.Fatalf("NewVerifier: %v", err)
	}

	return keys{signer: signer, verifier: verifier}
}

func (k keys) token(t *testing.T, userID uuid.UUID, role auth.Role) string {
	t.Helper()

	token, err := k.signer.Sign(userID, role)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	return token
}

func testHTTPConfig() httpserver.Config {
	return httpserver.Config{
		Host: "127.0.0.1", Port: "0", RWTimeout: 5 * time.Second, IdleTimeout: 5 * time.Second, BodyLimit: "64K",
		CORS: httpserver.CORSConfig{
			AllowedOrigins: []string{"*"}, AllowedMethods: []string{"GET", "POST", "DELETE"},
			AllowedHeaders: []string{"Authorization"}, ExposedHeaders: []string{"X-Request-ID"},
			AllowCredentials: false, MaxAgeSeconds: 0,
		},
	}
}

type fixture struct {
	e             *echo.Echo
	conversations *handlermocks.MockConversationService
	messages      *handlermocks.MockMessageService
	realtime      *handlermocks.MockRealtime
	userID        uuid.UUID
	otherID       uuid.UUID
	token         string
	adminToken    string
}

func newFixture(t *testing.T) fixture {
	t.Helper()

	k := newKeys(t)
	ctrl := gomock.NewController(t)
	f := fixture{
		e:             nil,
		conversations: handlermocks.NewMockConversationService(ctrl),
		messages:      handlermocks.NewMockMessageService(ctrl),
		realtime:      handlermocks.NewMockRealtime(ctrl),
		userID:        uuid.New(),
		otherID:       uuid.New(),
		token:         "",
		adminToken:    "",
	}
	f.token = k.token(t, f.userID, auth.RoleUser)
	f.adminToken = k.token(t, uuid.New(), auth.RoleAdmin)

	h := handler.New(f.conversations, f.messages, f.realtime, handler.TURNConfig{
		Enabled: true, URL: " turn:turn.example.com:3478 ", Username: "u", Credential: "c",
	})

	socket := func(echo.Context) error {
		t.Error("socket handler reached in an HTTP test")

		return nil
	}

	e, err := server.New(testHTTPConfig(), zap.NewNop(), k.verifier, h, server.Sockets{Chat: socket, Calls: socket})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	f.e = e

	return f
}

func (f fixture) do(t *testing.T, method, target, token, body string) *httptest.ResponseRecorder {
	t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}

	req := httptest.NewRequestWithContext(t.Context(), method, target, reader)
	if body != "" {
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	}

	if token != "" {
		req.Header.Set(echo.HeaderAuthorization, "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	f.e.ServeHTTP(rec, req)

	return rec
}

func (f fixture) conversation() *aggregate.Conversation {
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)

	return &aggregate.Conversation{
		ID:             entity.NewConversationID(),
		User1ID:        entity.UserID(f.userID),
		User2ID:        entity.UserID(f.otherID),
		CreatedAt:      now,
		UpdatedAt:      now,
		DeletedAtUser1: nil,
		DeletedAtUser2: nil,
	}
}

func message(convID entity.ConversationID, senderID uuid.UUID, content string) *aggregate.Message {
	return &aggregate.Message{
		ID:              entity.NewMessageID(),
		ConversationID:  convID,
		SenderID:        entity.UserID(senderID),
		ClientMessageID: nil,
		Content:         content,
		Status:          entity.MessageStatusSent,
		SentAt:          time.Date(2026, 12, 20, 10, 1, 0, 0, time.UTC),
		IsEdited:        false,
		EditedAt:        nil,
	}
}

func expectStatus(t *testing.T, rec *httptest.ResponseRecorder, status int) {
	t.Helper()

	if rec.Code != status {
		t.Fatalf("expected %d, got %d: %s", status, rec.Code, rec.Body.String())
	}
}

func expectProblem(t *testing.T, rec *httptest.ResponseRecorder, status int) string {
	t.Helper()

	expectStatus(t, rec, status)

	if got := rec.Header().Get(echo.HeaderContentType); got != "application/problem+json" {
		t.Fatalf("expected a problem, got content type %q", got)
	}

	var p struct {
		Status int    `json:"status"`
		Detail string `json:"detail"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil || p.Status != status {
		t.Fatalf("bad problem body %q: %v", rec.Body.String(), err)
	}

	return p.Detail
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()

	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}

	return v
}

// TestAccess pins the operations that run without an access token (none) and
// checks that every other route, the two sockets included, answers 401 without one.
func TestAccess(t *testing.T) {
	t.Parallel()

	spec, err := api.Spec()
	if err != nil {
		t.Fatalf("api.Spec: %v", err)
	}

	httpservertest.AssertAccess(t, newFixture(t).e, spec, nil)
}

func TestUnknownRoute(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	expectProblem(t, f.do(t, http.MethodGet, "/v1/chat/nothing-here", f.token, ""), http.StatusNotFound)
}

func TestGetInbox(t *testing.T) {
	t.Parallel()

	t.Run("returns items with last message and unread count", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		conv := f.conversation()
		last := message(conv.ID, f.otherID, "hi")
		f.conversations.EXPECT().Inbox(gomock.Any(), f.userID, 5, 10).Return([]dto.InboxItem{
			{Conversation: conv, LastMessage: last, UnreadCount: 3},
			{Conversation: f.conversation(), LastMessage: nil, UnreadCount: 0},
		}, nil)

		rec := f.do(t, http.MethodGet, "/v1/chat/inbox?limit=5&offset=10", f.token, "")
		expectStatus(t, rec, http.StatusOK)

		inbox := decode[oapi.Inbox](t, rec)
		if len(inbox.Items) != 2 || inbox.Items[0].UnreadCount != 3 || inbox.Items[0].LastMessage == nil ||
			inbox.Items[0].LastMessage.Id != last.ID.UUID() || inbox.Items[1].LastMessage != nil {
			t.Fatalf("unexpected inbox: %s", rec.Body.String())
		}

		if ids := inbox.Items[0].Conversation.ParticipantIds; len(ids) != 2 || ids[0] != f.userID || ids[1] != f.otherID {
			t.Fatalf("unexpected participant ids: %v", ids)
		}
	})

	t.Run("limit defaults to 20", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.conversations.EXPECT().Inbox(gomock.Any(), f.userID, 20, 0).Return(nil, nil)

		rec := f.do(t, http.MethodGet, "/v1/chat/inbox", f.token, "")
		expectStatus(t, rec, http.StatusOK)

		if got := strings.TrimSpace(rec.Body.String()); got != `{"items":[]}` {
			t.Fatalf("expected an empty items array, got %s", got)
		}
	})

	t.Run("out-of-range limit is rejected before the service", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodGet, "/v1/chat/inbox?limit=101", f.token, ""), http.StatusBadRequest)
	})

	t.Run("needs a token", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodGet, "/v1/chat/inbox", "", ""), http.StatusUnauthorized)
	})

	t.Run("internal errors stay hidden", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.conversations.EXPECT().Inbox(gomock.Any(), f.userID, 20, 0).
			Return(nil, errs.ErrInternal("failed", io.ErrUnexpectedEOF))

		detail := expectProblem(t, f.do(t, http.MethodGet, "/v1/chat/inbox", f.token, ""), http.StatusInternalServerError)
		if strings.Contains(detail, "EOF") || strings.Contains(detail, "failed") {
			t.Fatalf("internal text leaked: %q", detail)
		}
	})
}

func TestRemoveFromInbox(t *testing.T) {
	t.Parallel()

	t.Run("removes it", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		convID := uuid.New()
		f.conversations.EXPECT().RemoveFromInbox(gomock.Any(), convID, f.userID).Return(nil)

		expectStatus(t, f.do(t, http.MethodDelete, "/v1/chat/inbox/"+convID.String(), f.token, ""), http.StatusNoContent)
	})

	t.Run("someone else's conversation is 403", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		convID := uuid.New()
		f.conversations.EXPECT().RemoveFromInbox(gomock.Any(), convID, f.userID).
			Return(errs.ErrNotParticipant("you are not a participant of this conversation"))

		expectProblem(t, f.do(t, http.MethodDelete, "/v1/chat/inbox/"+convID.String(), f.token, ""), http.StatusForbidden)
	})

	t.Run("id must be a uuid", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodDelete, "/v1/chat/inbox/not-a-uuid", f.token, ""), http.StatusBadRequest)
	})
}

func TestStartConversation(t *testing.T) {
	t.Parallel()

	body := func(id uuid.UUID) string { return `{"recipient_id":"` + id.String() + `"}` }

	for name, created := range map[string]bool{"new is 201": true, "existing is 200": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			conv := f.conversation()
			f.conversations.EXPECT().Start(gomock.Any(), f.userID, f.otherID).Return(conv, created, nil)
			f.realtime.EXPECT().ConversationStarted(conv)

			want := http.StatusOK
			if created {
				want = http.StatusCreated
			}

			rec := f.do(t, http.MethodPost, "/v1/chat/conversations", f.token, body(f.otherID))
			expectStatus(t, rec, want)

			if got := decode[oapi.Conversation](t, rec); got.Id != conv.ID.UUID() {
				t.Fatalf("unexpected conversation: %s", rec.Body.String())
			}
		})
	}

	for name, tc := range map[string]struct {
		err    error
		status int
	}{
		"user service down is 503": {errs.ErrDependencyUnavailable("unavailable", io.EOF), http.StatusServiceUnavailable},
		"unknown recipient is 404": {errs.ErrUserNotFound("the recipient does not exist"), http.StatusNotFound},
		"yourself is 400":          {errs.ErrSelfConversation("no"), http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			f.conversations.EXPECT().Start(gomock.Any(), f.userID, f.otherID).Return(nil, false, tc.err)

			expectProblem(t, f.do(t, http.MethodPost, "/v1/chat/conversations", f.token, body(f.otherID)), tc.status)
		})
	}

	t.Run("recipient must be a uuid", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodPost, "/v1/chat/conversations", f.token, `{"recipient_id":"x"}`),
			http.StatusBadRequest)
	})
}

func TestGetConversation(t *testing.T) {
	t.Parallel()

	t.Run("returns it", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		conv := f.conversation()
		f.conversations.EXPECT().Get(gomock.Any(), conv.ID.UUID(), f.userID).Return(conv, nil)

		rec := f.do(t, http.MethodGet, "/v1/chat/conversations/"+conv.ID.String(), f.token, "")
		expectStatus(t, rec, http.StatusOK)

		if got := decode[oapi.Conversation](t, rec); got.Id != conv.ID.UUID() || !got.UpdatedAt.Equal(conv.UpdatedAt) {
			t.Fatalf("unexpected conversation: %s", rec.Body.String())
		}
	})

	for name, tc := range map[string]struct {
		err    error
		status int
	}{
		"not yours is 403": {errs.ErrNotParticipant("not yours"), http.StatusForbidden},
		"missing is 404":   {errs.ErrConversationNotFound("missing"), http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			convID := uuid.New()
			f.conversations.EXPECT().Get(gomock.Any(), convID, f.userID).Return(nil, tc.err)

			expectProblem(t, f.do(t, http.MethodGet, "/v1/chat/conversations/"+convID.String(), f.token, ""), tc.status)
		})
	}
}

func TestDeleteConversation(t *testing.T) {
	t.Parallel()

	t.Run("participant deletes it for both", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		conv := f.conversation()
		f.conversations.EXPECT().Delete(gomock.Any(), conv.ID.UUID(), f.userID, false).Return(conv, nil)
		f.realtime.EXPECT().ConversationUpdated(conv)

		expectStatus(t, f.do(t, http.MethodDelete, "/v1/chat/conversations/"+conv.ID.String(), f.token, ""),
			http.StatusNoContent)
	})

	t.Run("an admin may delete any", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		conv := f.conversation()
		f.conversations.EXPECT().Delete(gomock.Any(), conv.ID.UUID(), gomock.Any(), true).Return(conv, nil)
		f.realtime.EXPECT().ConversationUpdated(conv)

		expectStatus(t, f.do(t, http.MethodDelete, "/v1/chat/conversations/"+conv.ID.String(), f.adminToken, ""),
			http.StatusNoContent)
	})

	t.Run("not yours is 403", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		convID := uuid.New()
		f.conversations.EXPECT().Delete(gomock.Any(), convID, f.userID, false).Return(nil, errs.ErrNotParticipant("no"))

		expectProblem(t, f.do(t, http.MethodDelete, "/v1/chat/conversations/"+convID.String(), f.token, ""),
			http.StatusForbidden)
	})
}

func TestListMessages(t *testing.T) {
	t.Parallel()

	t.Run("pages with before", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		conv := f.conversation()
		before := uuid.New()
		msg := message(conv.ID, f.otherID, "hello")
		edited := time.Date(2026, 12, 20, 10, 5, 0, 0, time.UTC)
		msg.EditedAt = &edited
		f.messages.EXPECT().List(gomock.Any(), conv.ID.UUID(), f.userID, &before, 2).
			Return([]*aggregate.Message{msg}, nil)

		target := "/v1/chat/conversations/" + conv.ID.String() + "/messages?limit=2&before=" + before.String()
		rec := f.do(t, http.MethodGet, target, f.token, "")
		expectStatus(t, rec, http.StatusOK)

		list := decode[oapi.MessageList](t, rec)
		if len(list.Items) != 1 || list.Items[0].Id != msg.ID.UUID() || list.Items[0].Status != oapi.Sent ||
			list.Items[0].EditedAt == nil || strings.Contains(rec.Body.String(), "is_edited") {
			t.Fatalf("unexpected messages: %s", rec.Body.String())
		}
	})

	t.Run("without before", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		convID := uuid.New()
		f.messages.EXPECT().List(gomock.Any(), convID, f.userID, nil, 20).Return(nil, nil)

		rec := f.do(t, http.MethodGet, "/v1/chat/conversations/"+convID.String()+"/messages", f.token, "")
		expectStatus(t, rec, http.StatusOK)

		if !strings.Contains(rec.Body.String(), `"items":[]`) {
			t.Fatalf("expected an empty items array, got %s", rec.Body.String())
		}
	})

	t.Run("a cursor from another conversation is 400", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		convID, before := uuid.New(), uuid.New()
		f.messages.EXPECT().List(gomock.Any(), convID, f.userID, &before, 20).
			Return(nil, errs.ErrInvalidInput("before must be the id of a message in this conversation", nil))

		target := "/v1/chat/conversations/" + convID.String() + "/messages?before=" + before.String()
		expectProblem(t, f.do(t, http.MethodGet, target, f.token, ""), http.StatusBadRequest)
	})

	t.Run("before must be a uuid", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		target := "/v1/chat/conversations/" + uuid.NewString() + "/messages?before=1"
		expectProblem(t, f.do(t, http.MethodGet, target, f.token, ""), http.StatusBadRequest)
	})
}

func TestSendMessage(t *testing.T) {
	t.Parallel()

	const body = `{"content":"hello","client_message_id":"c-1"}`

	t.Run("new message is 201 and reaches the recipient's socket", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		conv := f.conversation()
		msg := message(conv.ID, f.userID, "hello")
		clientID := "c-1"
		f.messages.EXPECT().Send(gomock.Any(), conv.ID.UUID(), f.userID, "hello", &clientID).
			Return(dto.SentMessage{Message: msg, RecipientID: f.otherID, Created: true}, nil)
		f.realtime.EXPECT().NewMessage(msg, f.otherID)

		rec := f.do(t, http.MethodPost, "/v1/chat/conversations/"+conv.ID.String()+"/messages", f.token, body)
		expectStatus(t, rec, http.StatusCreated)

		if got := decode[oapi.Message](t, rec); got.Id != msg.ID.UUID() || got.Content != "hello" {
			t.Fatalf("unexpected message: %s", rec.Body.String())
		}
	})

	t.Run("a repeat is 200 and pushes nothing", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		conv := f.conversation()
		msg := message(conv.ID, f.userID, "hello")
		f.messages.EXPECT().Send(gomock.Any(), conv.ID.UUID(), f.userID, "hello", gomock.Any()).
			Return(dto.SentMessage{Message: msg, RecipientID: f.otherID, Created: false}, nil)

		rec := f.do(t, http.MethodPost, "/v1/chat/conversations/"+conv.ID.String()+"/messages", f.token, body)
		expectStatus(t, rec, http.StatusOK)
	})

	for name, tc := range map[string]struct {
		err    error
		status int
	}{
		"client id reused is 409": {errs.ErrClientMessageIDReused("reused", nil), http.StatusConflict},
		"not yours is 403":        {errs.ErrNotParticipant("no"), http.StatusForbidden},
		"blank content is 400":    {errs.ErrEmptyContent("empty"), http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			convID := uuid.New()
			f.messages.EXPECT().Send(gomock.Any(), convID, f.userID, gomock.Any(), gomock.Any()).
				Return(dto.SentMessage{}, tc.err)

			expectProblem(t, f.do(t, http.MethodPost, "/v1/chat/conversations/"+convID.String()+"/messages", f.token, body),
				tc.status)
		})
	}

	for name, bad := range map[string]string{
		"empty content":      `{"content":""}`,
		"content too long":   `{"content":"` + strings.Repeat("a", 4001) + `"}`,
		"client id too long": `{"content":"x","client_message_id":"` + strings.Repeat("a", 129) + `"}`,
		"missing content":    `{}`,
		"not json":           `{"content":`,
	} {
		t.Run(name+" is rejected before the service", func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			expectProblem(t, f.do(t, http.MethodPost, "/v1/chat/conversations/"+uuid.NewString()+"/messages", f.token, bad),
				http.StatusBadRequest)
		})
	}
}

func TestDeleteMessage(t *testing.T) {
	t.Parallel()

	t.Run("sender deletes it and the recipient is told", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		msg := message(entity.NewConversationID(), f.userID, "x")
		f.messages.EXPECT().Delete(gomock.Any(), msg.ID.UUID(), f.userID).
			Return(dto.ChangedMessage{Message: msg, NotifyID: f.otherID}, nil)
		f.realtime.EXPECT().MessageDeleted(msg, f.otherID)

		expectStatus(t, f.do(t, http.MethodDelete, "/v1/chat/messages/"+msg.ID.String(), f.token, ""), http.StatusNoContent)
	})

	for name, tc := range map[string]struct {
		err    error
		status int
	}{
		"not the sender is 403": {errs.ErrNotMessageSender("no"), http.StatusForbidden},
		"missing is 404":        {errs.ErrMessageNotFound("missing"), http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			msgID := uuid.New()
			f.messages.EXPECT().Delete(gomock.Any(), msgID, f.userID).Return(dto.ChangedMessage{}, tc.err)

			expectProblem(t, f.do(t, http.MethodDelete, "/v1/chat/messages/"+msgID.String(), f.token, ""), tc.status)
		})
	}
}

func TestGetIceServers(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	rec := f.do(t, http.MethodGet, "/v1/calls/ice-servers", f.token, "")
	expectStatus(t, rec, http.StatusOK)

	servers := decode[oapi.IceServers](t, rec).IceServers
	if len(servers) != 2 || servers[0].Urls[0] != "stun:stun.l.google.com:19302" || servers[0].Username != nil ||
		servers[1].Urls[0] != "turn:turn.example.com:3478" || servers[1].Username == nil || *servers[1].Username != "u" {
		t.Fatalf("unexpected ice servers: %s", rec.Body.String())
	}
}

func TestHealth(t *testing.T) {
	t.Parallel()

	httpservertest.AssertHealth(t, newFixture(t).e)
}

func TestSpec(t *testing.T) {
	t.Parallel()

	httpservertest.AssertSpec(t, newFixture(t).e, "../../../../api/openapi.bundled.yaml")
}
