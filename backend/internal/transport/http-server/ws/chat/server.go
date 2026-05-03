package chat

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/infrastructure/token"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/ws/session"
	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"golang.org/x/net/websocket"
)

// TODO: remake to use the HTTP middleware.
// TODO: Add redis pub/sub
// TODO: gorilla/websocket + make it handler in HTTP router

const defaultInboxLimit = 50
const recentClientMessageTTL = 24 * time.Hour

var (
	_ ConversationService = (*application.ConversationService)(nil)
	_ MessageService      = (*application.MessageService)(nil)
)

type recentClientMessage struct {
	message        *aggregate.Message
	conversationID uuid.UUID
	senderID       uuid.UUID
	content        string
	expiresAt      time.Time
}

type ConversationService interface {
	GetOrCreate(ctx context.Context, senderID, recipientID uuid.UUID) (*aggregate.Conversation, error)
	GetConversation(ctx context.Context, convID, requesterID uuid.UUID) (*aggregate.Conversation, error)
	GetInbox(ctx context.Context, userID uuid.UUID, limit, offset uint64) ([]*aggregate.Conversation, error)
	DeleteInbox(ctx context.Context, userID uuid.UUID) error
	DeleteConversation(ctx context.Context, convID uuid.UUID) error
	DeleteConversationForUser(ctx context.Context, convID, userID uuid.UUID) error
}

type MessageService interface {
	SendMessage(ctx context.Context, convID, senderID uuid.UUID, content string) (*aggregate.Message, error)
	GetMessages(ctx context.Context, convID, requesterID uuid.UUID, limit, offset uint64) ([]*aggregate.Message, error)
	MarkRead(ctx context.Context, msgID, readerID uuid.UUID) error
	EditMessage(ctx context.Context, msgID, senderID uuid.UUID, newContent string) error
	DeleteMessage(ctx context.Context, msgID, senderID uuid.UUID) error
	MarkDelivered(ctx context.Context, msgID uuid.UUID) error
	GetUnreadCount(ctx context.Context, convID, readerID uuid.UUID) (int64, error)
	GetMessage(ctx context.Context, msgID uuid.UUID) (*aggregate.Message, error)
}

// Server is the public WebSocket lifecycle manager.
// It owns the hub and exposes the WS endpoint via InitEndpoint.
type Server struct {
	hub                    *session.Hub
	msgSvc                 MessageService
	convSvc                ConversationService
	signingKey             []byte
	l                      *zap.Logger
	recentClientMessages   map[string]recentClientMessage
	recentClientMessagesMu sync.Mutex
}

func NewServer(l *zap.Logger, signingKey []byte, msgSvc MessageService, convSvc ConversationService) *Server {
	return &Server{
		hub:                  session.NewHub(l, "chat"),
		msgSvc:               msgSvc,
		signingKey:           signingKey,
		l:                    l,
		convSvc:              convSvc,
		recentClientMessages: make(map[string]recentClientMessage),
	}
}

func recentClientMessageKey(senderID uuid.UUID, clientMessageID string) string {
	return senderID.String() + ":" + clientMessageID
}

func (s *Server) getRecentClientMessage(senderID uuid.UUID, clientMessageID string) (*aggregate.Message, bool) {
	if clientMessageID == "" {
		return nil, false
	}

	s.recentClientMessagesMu.Lock()
	defer s.recentClientMessagesMu.Unlock()

	if s.recentClientMessages == nil {
		s.recentClientMessages = make(map[string]recentClientMessage)
		return nil, false
	}

	now := time.Now()
	key := recentClientMessageKey(senderID, clientMessageID)
	record, ok := s.recentClientMessages[key]
	if !ok {
		return nil, false
	}
	if now.After(record.expiresAt) {
		delete(s.recentClientMessages, key)
		return nil, false
	}
	return record.message, true
}

func (s *Server) rememberClientMessage(clientMessageID string, msg *aggregate.Message) {
	if clientMessageID == "" || msg == nil {
		return
	}

	s.recentClientMessagesMu.Lock()
	defer s.recentClientMessagesMu.Unlock()

	if s.recentClientMessages == nil {
		s.recentClientMessages = make(map[string]recentClientMessage)
	}

	now := time.Now()
	for key, record := range s.recentClientMessages {
		if now.After(record.expiresAt) {
			delete(s.recentClientMessages, key)
		}
	}

	s.recentClientMessages[recentClientMessageKey(msg.SenderID.UUID(), clientMessageID)] = recentClientMessage{
		message:        msg,
		conversationID: msg.ConversationID.UUID(),
		senderID:       msg.SenderID.UUID(),
		content:        msg.Content,
		expiresAt:      now.Add(recentClientMessageTTL),
	}
}

// InitEndpoint registers GET /chat/ws on the provided Echo group.
// JWT auth is handled inside the handler because WebSocket upgrade requests
// cannot carry an Authorization header from mobile clients — the token is
// passed as a query parameter: ?token=<access_token>.
func (s *Server) InitEndpoint(api *echo.Group) {
	api.GET("/chat/ws", s.handleWS)
}

// SendToUser enqueues a ServerEvent for push-delivery to userID.
// Drops silently if the user is offline or the buffer is full.
func (s *Server) SendToUser(userID string, event *serverEvent) {
	s.hub.SendToUser(userID, event)
}

// NotifyConversationPresence sends both participants the latest online state for
// their new conversation partner. This covers conversations created after both
// users already connected, where the initial presence snapshot could not include
// them yet.
func (s *Server) NotifyConversationPresence(conv *aggregate.Conversation) {
	if conv == nil {
		return
	}

	user1ID := conv.User1ID.String()
	user2ID := conv.User2ID.String()

	s.hub.SendToUser(user1ID, NewPresenceUpdateEvent(user2ID, statusForOnline(s.hub.IsOnline(user2ID))))
	s.hub.SendToUser(user2ID, NewPresenceUpdateEvent(user1ID, statusForOnline(s.hub.IsOnline(user1ID))))
	s.hub.SendToUser(user1ID, NewConversationUpdatedEvent(conv.ID.String()))
	s.hub.SendToUser(user2ID, NewConversationUpdatedEvent(conv.ID.String()))
}

// Stop closes every active WebSocket connection. Call during graceful shutdown.
func (s *Server) Stop() {
	s.hub.DisconnectAll()
	s.l.Info("chat ws server stopped")
}

func (s *Server) handleWS(c echo.Context) error {
	logging := s.l.With(zap.String("usecase", "ChatWebSocket"))

	rawToken := strings.TrimSpace(c.QueryParam("token"))
	if rawToken == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing token query parameter"})
	}

	claims, err := token.ValidateAccessToken(rawToken, s.signingKey)
	if err != nil {
		logging.Warn("ws auth failed", zap.Error(err))
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid or expired token"})
	}

	ctx := utils.WithUserID(c.Request().Context(), claims.UserID)
	ctx = utils.WithUserRole(ctx, claims.Role)
	c.SetRequest(c.Request().WithContext(ctx))

	userID := claims.UserID

	wsUpgrader := websocket.Server{
		Handshake: func(_ *websocket.Config, _ *http.Request) error { return nil },
		Handler: func(conn *websocket.Conn) {
			client := s.hub.Connect(userID.String(), conn)

			logging.Info("ws client connected",
				zap.String("user_id", userID.String()),
				zap.String("role", claims.Role),
			)

			if err = s.broadcastPresenceUpdate(ctx, StatusOnline, userID); err != nil {
				logging.Warn("failed to broadcast presence update on connect", zap.Error(err), zap.String("user_id", userID.String()))
			}

			// Send the newly-connected user a snapshot of which conversation
			// partners are already online - they missed the earlier presence
			// broadcasts that fired before they connected (later-joiner problem)
			s.sendPresenceSnapshotToUser(ctx, userID)

			defer func() {
				if s.hub.Disconnect(client) {
					if err = s.broadcastPresenceUpdate(ctx, StatusOffline, userID); err != nil {
						logging.Warn("failed to broadcast presence update on disconnect", zap.Error(err), zap.String("user_id", userID.String()))
					}
				}
				logging.Info("ws client disconnected", zap.String("user_id", userID.String()))
			}()

			for {
				var event ClientEvent
				if err = websocket.JSON.Receive(conn, &event); err != nil {
					logging.Warn("ws receive failed",
						zap.Error(err),
						zap.String("user_id", userID.String()),
					)
					return
				}

				if err = s.handleWSEvent(ctx, userID, event, logging); err != nil {
					logging.Warn("ws event failed",
						zap.Error(err),
						zap.String("type", event.Type),
						zap.String("user_id", userID.String()),
					)
					s.hub.SendToUser(userID.String(), NewErrorEvent("ws event error: "+err.Error()))
				}
			}
		},
	}
	wsUpgrader.ServeHTTP(c.Response(), c.Request())
	return nil
}

// handleWSEvent dispatches an incoming client event. All outbound messages are
// enqueued via hub.SendToUser so they flow through the single writer goroutine —
// there are no concurrent writes to the connection.
func (s *Server) handleWSEvent(ctx context.Context, userID uuid.UUID, event ClientEvent, logging *zap.Logger) error {
	switch strings.ToLower(strings.TrimSpace(event.Type)) {
	case EventPing:
		return s.handlePing(userID)
	case EventSendMessage:
		return s.handleSendMessage(ctx, userID, logging, &event)
	case EventEditMessage:
		return s.handleEditMessage(ctx, userID, logging, &event)
	case EventMarkRead:
		return s.handleMarkRead(ctx, userID, &event)
	case EventMarkDelivered:
		return s.handleMarkDelivered(ctx, userID, logging, &event)
	case EventDeleteMessage:
		return s.handleDeleteMessage(ctx, userID, logging, &event)
	default:
		logging.Warn("ws unsupported event type",
			zap.String("type", event.Type),
			zap.String("user_id", userID.String()),
		)
		return fmt.Errorf("unsupported websocket event type: %s", event.Type)
	}
}

func (s *Server) sendPresenceSnapshotToUser(ctx context.Context, userID uuid.UUID) {
	convs, err := s.convSvc.GetInbox(ctx, userID, defaultInboxLimit, 0)
	if err != nil {
		return
	}

	for _, conv := range convs {
		otherID := conv.OtherParticipant(entity.UserID(userID)).UUID()
		if s.hub.IsOnline(otherID.String()) {
			s.hub.SendToUser(userID.String(), NewPresenceUpdateEvent(otherID.String(), StatusOnline))
		}
	}
}

func (s *Server) broadcastPresenceUpdate(ctx context.Context, status string, userID uuid.UUID) error {
	convs, err := s.convSvc.GetInbox(ctx, userID, defaultInboxLimit, 0)
	if err != nil {
		return err
	}

	broadcastUserIDs := make([]string, 0, len(convs))
	for _, conv := range convs {
		otherID := conv.OtherParticipant(entity.UserID(userID)).UUID()
		broadcastUserIDs = append(broadcastUserIDs, otherID.String())
	}

	for _, uid := range broadcastUserIDs {
		s.hub.SendToUser(uid, NewPresenceUpdateEvent(userID.String(), status))
	}

	s.l.Info("ws presence update",
		zap.String("user_id", userID.String()),
		zap.Int("conversation_count", len(convs)),
	)
	return nil
}

func statusForOnline(isOnline bool) string {
	if isOnline {
		return StatusOnline
	}
	return StatusOffline
}

func parseWSUUID(raw, field string) (uuid.UUID, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return uuid.Nil, fmt.Errorf("%s is required", field)
	}
	id, err := uuid.Parse(trimmed)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s must be a valid UUID", field)
	}
	return id, nil
}
