package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/auth"

	"github.com/estmaxime/parkly/services/chatting/api"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/entity"
	"github.com/estmaxime/parkly/services/chatting/internal/service/dto"
	"github.com/estmaxime/parkly/services/chatting/internal/service/errs"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/http/handler"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/http/server"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/ws/calls"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/ws/chat"
	handlermocks "github.com/estmaxime/parkly/services/chatting/mocks/handler"
	wsmocks "github.com/estmaxime/parkly/services/chatting/mocks/ws"
)

const frameTimeout = 5 * time.Second

// socketFixture runs the whole HTTP server, sockets included, on a real port.
type socketFixture struct {
	url             string
	keys            keys
	chatConvs       *wsmocks.MockConversationService
	chatMessages    *wsmocks.MockMessageService
	callConvs       *wsmocks.MockConversationAccessor
	callUserService *wsmocks.MockUserService
	restMessages    *handlermocks.MockMessageService
	alice, bob      uuid.UUID
	aliceToken      string
	bobToken        string
	conversation    *aggregate.Conversation
	restServerURL   string
}

func newSocketFixture(t *testing.T) socketFixture {
	t.Helper()

	ctrl := gomock.NewController(t)
	k := newKeys(t)
	alice, bob := uuid.New(), uuid.New()
	now := time.Now().UTC()

	f := socketFixture{
		url:             "",
		keys:            k,
		chatConvs:       wsmocks.NewMockConversationService(ctrl),
		chatMessages:    wsmocks.NewMockMessageService(ctrl),
		callConvs:       wsmocks.NewMockConversationAccessor(ctrl),
		callUserService: wsmocks.NewMockUserService(ctrl),
		restMessages:    handlermocks.NewMockMessageService(ctrl),
		alice:           alice,
		bob:             bob,
		aliceToken:      k.token(t, alice, auth.RoleUser),
		bobToken:        k.token(t, bob, auth.RoleUser),
		conversation: &aggregate.Conversation{
			ID: entity.NewConversationID(), User1ID: entity.UserID(alice), User2ID: entity.UserID(bob),
			CreatedAt: now, UpdatedAt: now, DeletedAtUser1: nil, DeletedAtUser2: nil,
		},
		restServerURL: "",
	}

	// Presence: each is the other's only partner.
	f.chatConvs.EXPECT().PartnerIDs(gomock.Any(), alice).Return([]uuid.UUID{bob}, nil).AnyTimes()
	f.chatConvs.EXPECT().PartnerIDs(gomock.Any(), bob).Return([]uuid.UUID{alice}, nil).AnyTimes()

	spec, err := api.Spec()
	if err != nil {
		t.Fatalf("api.Spec: %v", err)
	}

	chatServer, err := chat.NewServer(zap.NewNop(), spec, f.chatConvs, f.chatMessages)
	if err != nil {
		t.Fatalf("chat.NewServer: %v", err)
	}

	callServer, err := calls.NewServer(zap.NewNop(), spec, f.callConvs, f.callUserService)
	if err != nil {
		t.Fatalf("calls.NewServer: %v", err)
	}

	h := handler.New(handlermocks.NewMockConversationService(ctrl), f.restMessages, chatServer, handler.TURNConfig{
		Enabled: false, URL: "", Username: "", Credential: "",
	})

	e, err := server.New(testHTTPConfig(), zap.NewNop(), k.verifier, h, server.Sockets{
		Chat: chatServer.Handle, Calls: callServer.Handle,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	ts := httptest.NewServer(e)

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), frameTimeout)
		defer cancel()

		if err := chatServer.Shutdown(ctx); err != nil {
			t.Errorf("chat Shutdown: %v", err)
		}

		if err := callServer.Shutdown(ctx); err != nil {
			t.Errorf("calls Shutdown: %v", err)
		}

		ts.Close()
	})

	f.url = "ws" + strings.TrimPrefix(ts.URL, "http")
	f.restServerURL = ts.URL

	return f
}

// client is one side of a socket.
type client struct {
	t    *testing.T
	conn *websocket.Conn
}

func (f socketFixture) dial(t *testing.T, path, token string) client {
	t.Helper()

	conn, resp, err := websocket.DefaultDialer.DialContext(t.Context(), f.url+path+"?token="+token, nil)
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}

	if err != nil {
		t.Fatalf("dial %s: %v", path, err)
	}

	t.Cleanup(func() { _ = conn.Close() })

	return client{t: t, conn: conn}
}

func (c client) send(frame string) {
	c.t.Helper()

	if err := c.conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
		c.t.Fatalf("write frame: %v", err)
	}
}

type serverFrame struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

// next returns the next frame of type want, skipping presence updates unless
// those are wanted. Any other frame fails the test.
func (c client) next(want string) map[string]any {
	c.t.Helper()

	for {
		if err := c.conn.SetReadDeadline(time.Now().Add(frameTimeout)); err != nil {
			c.t.Fatalf("set read deadline: %v", err)
		}

		_, data, err := c.conn.ReadMessage()
		if err != nil {
			c.t.Fatalf("waiting for %s: %v", want, err)
		}

		var frame serverFrame
		if err = json.Unmarshal(data, &frame); err != nil {
			c.t.Fatalf("decode frame %s: %v", data, err)
		}

		if frame.Type == "presence_update" && want != "presence_update" {
			continue
		}

		if frame.Type != want {
			c.t.Fatalf("expected a %s frame, got %s", want, data)
		}

		var payload map[string]any
		if err = json.Unmarshal(frame.Data, &payload); err != nil {
			c.t.Fatalf("decode data of %s: %v", data, err)
		}

		return payload
	}
}

// field returns the object under key.
func field(t *testing.T, m map[string]any, key string) map[string]any {
	t.Helper()

	v, ok := m[key].(map[string]any)
	if !ok {
		t.Fatalf("%s is not an object in %v", key, m)
	}

	return v
}

// text returns the string under key.
func text(t *testing.T, m map[string]any, key string) string {
	t.Helper()

	v, ok := m[key].(string)
	if !ok {
		t.Fatalf("%s is not a string in %v", key, m)
	}

	return v
}

// connectChat connects bob, then alice, and waits until alice saw bob online,
// so both sockets are registered.
func (f socketFixture) connectChat(t *testing.T) (client, client) {
	t.Helper()

	bob := f.dial(t, server.ChatSocketPath, f.bobToken)
	alice := f.dial(t, server.ChatSocketPath, f.aliceToken)

	if got := alice.next("presence_update"); got["user_id"] != f.bob.String() || got["status"] != "online" {
		t.Fatalf("unexpected presence: %v", got)
	}

	if got := bob.next("presence_update"); got["user_id"] != f.alice.String() || got["status"] != "online" {
		t.Fatalf("unexpected presence: %v", got)
	}

	return alice, bob
}

func (f socketFixture) message(senderID uuid.UUID, content string) *aggregate.Message {
	return &aggregate.Message{
		ID: entity.NewMessageID(), ConversationID: f.conversation.ID, SenderID: entity.UserID(senderID),
		ClientMessageID: nil, Content: content, Status: entity.MessageStatusSent, SentAt: time.Now().UTC(),
		IsEdited: false, EditedAt: nil,
	}
}

func TestChatSocket(t *testing.T) {
	t.Parallel()

	t.Run("send_message acks the sender, reaches the recipient and is marked delivered", func(t *testing.T) {
		t.Parallel()

		f := newSocketFixture(t)
		alice, bob := f.connectChat(t)

		msg := f.message(f.alice, "hello")
		clientID := "c-1"
		f.chatMessages.EXPECT().Send(gomock.Any(), f.conversation.ID.UUID(), f.alice, "hello", &clientID).
			Return(dto.SentMessage{Message: msg, RecipientID: f.bob, Created: true}, nil)
		f.chatMessages.EXPECT().MarkDelivered(gomock.Any(), msg.ID.UUID()).Return(nil)

		alice.send(`{"type":"send_message","conversation_id":"` + f.conversation.ID.String() +
			`","content":"hello","client_message_id":"c-1"}`)

		sent := alice.next("message_sent")
		if sent["client_message_id"] != "c-1" || field(t, sent, "message")["id"] != msg.ID.String() {
			t.Fatalf("unexpected message_sent: %v", sent)
		}

		if got := bob.next("new_message"); got["id"] != msg.ID.String() || got["content"] != "hello" {
			t.Fatalf("unexpected new_message: %v", got)
		}

		if got := alice.next("marked_delivered"); got["message_id"] != msg.ID.String() {
			t.Fatalf("unexpected marked_delivered: %v", got)
		}
	})

	t.Run("an invalid frame gets an error with its client_message_id", func(t *testing.T) {
		t.Parallel()

		f := newSocketFixture(t)
		alice, _ := f.connectChat(t)

		alice.send(`{"type":"send_message","conversation_id":"nope","content":"x","client_message_id":"c-2"}`)

		if got := alice.next("error"); got["client_message_id"] != "c-2" || !strings.Contains(text(t, got, "message"), "conversation_id") {
			t.Fatalf("unexpected error frame: %v", got)
		}

		alice.send(`{"type":"mark_delivered","message_id":"` + uuid.NewString() + `"}`)

		if got := alice.next("error"); !strings.Contains(text(t, got, "message"), "unsupported frame type") {
			t.Fatalf("unexpected error frame: %v", got)
		}
	})

	t.Run("service errors reach the sender, internal ones without their text", func(t *testing.T) {
		t.Parallel()

		f := newSocketFixture(t)
		alice, _ := f.connectChat(t)

		f.chatMessages.EXPECT().Send(gomock.Any(), gomock.Any(), f.alice, "a", gomock.Any()).
			Return(dto.SentMessage{}, errs.ErrNotParticipant("you are not a participant of this conversation"))
		f.chatMessages.EXPECT().Send(gomock.Any(), gomock.Any(), f.alice, "b", gomock.Any()).
			Return(dto.SentMessage{}, errs.ErrInternal("db down", context.DeadlineExceeded))

		alice.send(`{"type":"send_message","conversation_id":"` + uuid.NewString() + `","content":"a"}`)

		if got := alice.next("error"); got["message"] != "you are not a participant of this conversation" {
			t.Fatalf("unexpected error frame: %v", got)
		}

		alice.send(`{"type":"send_message","conversation_id":"` + uuid.NewString() + `","content":"b"}`)

		if got := alice.next("error"); strings.Contains(text(t, got, "message"), "db down") {
			t.Fatalf("internal error leaked: %v", got)
		}
	})

	t.Run("ping gets pong", func(t *testing.T) {
		t.Parallel()

		f := newSocketFixture(t)
		alice, _ := f.connectChat(t)

		alice.send(`{"type":"ping"}`)

		if got := alice.next("pong"); got["at"] == "" {
			t.Fatalf("unexpected pong: %v", got)
		}
	})

	t.Run("a message sent over REST reaches the recipient's socket", func(t *testing.T) {
		t.Parallel()

		f := newSocketFixture(t)
		_, bob := f.connectChat(t)

		msg := f.message(f.alice, "over rest")
		f.restMessages.EXPECT().Send(gomock.Any(), f.conversation.ID.UUID(), f.alice, "over rest", nil).
			Return(dto.SentMessage{Message: msg, RecipientID: f.bob, Created: true}, nil)
		f.chatMessages.EXPECT().MarkDelivered(gomock.Any(), msg.ID.UUID()).Return(nil)

		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost,
			f.restServerURL+"/v1/chat/conversations/"+f.conversation.ID.String()+"/messages",
			strings.NewReader(`{"content":"over rest"}`))
		if err != nil {
			t.Fatalf("new request: %v", err)
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+f.aliceToken)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("send over REST: %v", err)
		}

		_ = resp.Body.Close()

		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("expected 201, got %d", resp.StatusCode)
		}

		if got := bob.next("new_message"); got["id"] != msg.ID.String() {
			t.Fatalf("unexpected new_message: %v", got)
		}
	})

	t.Run("closing tells partners the user went offline", func(t *testing.T) {
		t.Parallel()

		f := newSocketFixture(t)
		alice, bob := f.connectChat(t)

		_ = alice.conn.Close()

		if got := bob.next("presence_update"); got["user_id"] != f.alice.String() || got["status"] != "offline" {
			t.Fatalf("unexpected presence: %v", got)
		}
	})
}

func TestCallSocket(t *testing.T) {
	t.Parallel()

	f := newSocketFixture(t)
	callID := uuid.New()

	f.callConvs.EXPECT().Get(gomock.Any(), f.conversation.ID.UUID(), f.alice).Return(f.conversation, nil)
	f.callUserService.EXPECT().DisplayName(gomock.Any(), f.alice).
		Return("", errs.ErrDependencyUnavailable("the user service is unavailable", context.Canceled))

	bob := f.dial(t, server.CallSocketPath, f.bobToken)
	alice := f.dial(t, server.CallSocketPath, f.aliceToken)

	alice.send(`{"type":"call_invite","call_id":"` + callID.String() + `","conversation_id":"` +
		f.conversation.ID.String() + `","sdp_offer":"offer-sdp","audio_only":true}`)

	incoming := bob.next("incoming_call")
	if incoming["call_id"] != callID.String() || incoming["caller_id"] != f.alice.String() ||
		incoming["caller_name"] != "" || incoming["sdp_offer"] != "offer-sdp" || incoming["audio_only"] != true {
		t.Fatalf("unexpected incoming_call: %v", incoming)
	}

	if got := alice.next("call_ringing"); got["call_id"] != callID.String() {
		t.Fatalf("unexpected call_ringing: %v", got)
	}

	// Only the callee may answer.
	alice.send(`{"type":"call_answer","call_id":"` + callID.String() + `","sdp_answer":"nope"}`)

	if got := alice.next("call_error"); got["code"] != "not_allowed" {
		t.Fatalf("unexpected call_error: %v", got)
	}

	bob.send(`{"type":"call_answer","call_id":"` + callID.String() + `","sdp_answer":"answer-sdp"}`)

	answered := alice.next("call_answered")
	if answered["sdp_answer"] != "answer-sdp" || answered["callee_id"] != f.bob.String() {
		t.Fatalf("unexpected call_answered: %v", answered)
	}

	bob.send(`{"type":"ice_candidate","call_id":"` + callID.String() +
		`","candidate":{"candidate":"candidate:1 1 udp 1 10.0.0.1 9 typ host","sdpMid":"0","sdpMLineIndex":0}}`)

	ice := alice.next("ice_candidate")
	if candidate, ok := ice["candidate"].(map[string]any); !ok || candidate["sdpMid"] != "0" {
		t.Fatalf("unexpected ice_candidate: %v", ice)
	}

	alice.send(`{"type":"call_hangup","call_id":"` + callID.String() + `"}`)

	if got := bob.next("call_ended"); got["reason"] != "completed" {
		t.Fatalf("unexpected call_ended: %v", got)
	}

	// The call is gone: answering it again is not_found.
	bob.send(`{"type":"call_answer","call_id":"` + callID.String() + `","sdp_answer":"late"}`)

	if got := bob.next("call_error"); got["code"] != "not_found" {
		t.Fatalf("unexpected call_error: %v", got)
	}
}

func TestSocketsRefuseBadTokens(t *testing.T) {
	t.Parallel()

	f := newSocketFixture(t)
	other := newKeys(t)

	for _, path := range []string{server.ChatSocketPath, server.CallSocketPath} {
		for name, token := range map[string]string{
			"no token":            "",
			"garbage":             "not-a-jwt",
			"signed by other key": other.token(t, f.alice, auth.RoleUser),
		} {
			conn, resp, err := websocket.DefaultDialer.DialContext(t.Context(), f.url+path+"?token="+token, nil)
			if err == nil {
				_ = conn.Close()

				t.Fatalf("%s with %s: handshake succeeded", path, name)
			}

			if resp == nil {
				t.Fatalf("%s with %s: no response: %v", path, name, err)
			}

			_ = resp.Body.Close()

			if resp.StatusCode != http.StatusUnauthorized || resp.Header.Get("Content-Type") != "application/problem+json" {
				t.Fatalf("%s with %s: got %d %q, want 401 problem", path, name, resp.StatusCode, resp.Header.Get("Content-Type"))
			}
		}
	}
}
