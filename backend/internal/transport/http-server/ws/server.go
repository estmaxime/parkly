package ws

import (
	"context"
	"fmt"
	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"net/http"
	"strings"
	"time"

	"github.com/PureTeamLead/parkly/internal/infrastructure/token"
	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"golang.org/x/net/websocket"
)

const defaultInboxLimit = 50

var (
	_ ConversationService = (*application.ConversationService)(nil)
	_ MessageService      = (*application.MessageService)(nil)
)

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
	hub        *hub
	msgSvc     MessageService
	convSvc    ConversationService
	signingKey []byte
	l          *zap.Logger
}

func NewServer(l *zap.Logger, signingKey []byte, msgSvc MessageService, convSvc ConversationService) *Server {
	return &Server{
		hub:        newHub(l),
		msgSvc:     msgSvc,
		signingKey: signingKey,
		l:          l,
		convSvc:    convSvc,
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
	s.hub.sendToUser(userID, event)
}

// Stop closes every active WebSocket connection. Call during graceful shutdown.
func (s *Server) Stop() {
	s.hub.disconnectAll()
	s.l.Info("ws server stopped")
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
			s.hub.connect(userID.String(), conn)

			logging.Info("ws client connected",
				zap.String("user_id", userID.String()),
				zap.String("role", claims.Role),
			)

			if err = s.broadcastPresenceUpdate(ctx, StatusOnline, userID); err != nil {
				logging.Warn("failed to broadcast presence update on connect", zap.Error(err), zap.String("user_id", userID.String()))
			}

			defer func() {
				if err = s.broadcastPresenceUpdate(ctx, StatusOffline, userID); err != nil {
					logging.Warn("failed to broadcast presence update on disconnect", zap.Error(err), zap.String("user_id", userID.String()))
				}
				s.hub.disconnect(userID.String())
				conn.Close()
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
					s.hub.sendToUser(userID.String(), NewErrorEvent("ws event error: "+err.Error()))
				}
			}
		},
	}
	wsUpgrader.ServeHTTP(c.Response(), c.Request())
	return nil
}

// handleWSEvent dispatches an incoming client event. All outbound messages are
// enqueued via hub.sendToUser so they flow through the single writer goroutine —
// there are no concurrent writes to the connection.
func (s *Server) handleWSEvent(ctx context.Context, userID uuid.UUID, event ClientEvent, logging *zap.Logger) error {
	switch strings.ToLower(strings.TrimSpace(event.Type)) {
	case EventPing:
		s.hub.sendToUser(userID.String(), &serverEvent{
			Type: "pong",
			Data: map[string]string{"at": time.Now().UTC().Format(time.RFC3339Nano)},
		})
		return nil

	case EventSendMessage:
		convID, err := parseWSUUID(event.ConvID, "conversation_id")
		if err != nil {
			return err
		}

		content := strings.TrimSpace(event.Content)
		if content == "" {
			return fmt.Errorf("content is required")
		}

		msg, err := s.msgSvc.SendMessage(ctx, convID, userID, content)
		if err != nil {
			return err
		}

		conv, err := s.convSvc.GetConversation(ctx, convID, userID)
		if err != nil {
			return err
		}

		otherUserID := conv.OtherParticipant(entity.UserID(userID)).UUID()
		s.hub.sendToUser(otherUserID.String(), NewSentMessageEvent(msg.ID.UUID(), content))

		logging.Info("ws message sent",
			zap.String("user_id", userID.String()),
			zap.String("conversation_id", convID.String()),
			zap.String("message_id", msg.ID.String()),
		)
		return nil

	case EventEditMessage:
		msgID, err := parseWSUUID(event.MessageID, "message_id")
		if err != nil {
			return err
		}

		msg, err := s.msgSvc.GetMessage(ctx, msgID)
		if err != nil {
			return err
		}

		conv, err := s.convSvc.GetConversation(ctx, msg.ConversationID.UUID(), userID)
		if err != nil {
			return err
		}

		if msg.SenderID.UUID() != userID {
			return fmt.Errorf("only the sender can edit a message")
		}

		newContent := strings.TrimSpace(event.Content)
		if newContent == "" {
			return fmt.Errorf("content is required")
		}

		if err = s.msgSvc.EditMessage(ctx, msgID, userID, newContent); err != nil {
			return err
		}

		s.hub.sendToUser(conv.OtherParticipant(entity.UserID(userID)).String(), NewEditedMessageEvent(msgID, newContent))
		logging.Info("ws message edited",
			zap.String("user_id", userID.String()),
			zap.String("message_id", msgID.String()),
		)
		return nil

	case EventMarkRead:
		msgID, err := parseWSUUID(event.MessageID, "message_id")
		if err != nil {
			return err
		}

		conv, err := s.convSvc.GetConversation(ctx, msgID, userID)
		if err != nil {
			return err
		}

		if err = s.msgSvc.MarkRead(ctx, msgID, userID); err != nil {
			return err
		}

		s.hub.sendToUser(conv.OtherParticipant(entity.UserID(userID)).String(), NewMarkedReadEvent(msgID.String()))
		return nil

	case EventMarkDelivered:
		msgID, err := parseWSUUID(event.MessageID, "message_id")
		if err != nil {
			return err
		}

		msg, err := s.msgSvc.GetMessage(ctx, msgID)
		if err != nil {
			return err
		}

		if msg.SenderID.UUID() != userID {
			return fmt.Errorf("only the sender can mark a message as delivered")
		}

		if err = s.msgSvc.MarkDelivered(ctx, msgID); err != nil {
			return err
		}

		s.hub.sendToUser(userID.String(), NewMarkedDeliveredEvent(msgID.String()))

		logging.Info("ws message marked delivered",
			zap.String("user_id", userID.String()),
			zap.String("message_id", msgID.String()),
		)
		return nil

	case EventDeleteMessage:
		msgID, err := parseWSUUID(event.MessageID, "message_id")
		if err != nil {
			return err
		}

		msg, err := s.msgSvc.GetMessage(ctx, msgID)
		if err != nil {
			return err
		}

		conv, err := s.convSvc.GetConversation(ctx, msg.ConversationID.UUID(), userID)
		if err != nil {
			return err
		}

		if msg.SenderID.UUID() != userID {
			return fmt.Errorf("only the sender can delete a message")
		}

		if err = s.msgSvc.DeleteMessage(ctx, msgID, userID); err != nil {
			return err
		}

		s.hub.sendToUser(conv.OtherParticipant(entity.UserID(userID)).String(), NewDeletedMessageEvent(msgID.String()))

		logging.Info("ws message deleted",
			zap.String("user_id", userID.String()),
			zap.String("message_id", msgID.String()),
		)
		return nil

	default:
		logging.Warn("ws unsupported event type",
			zap.String("type", event.Type),
			zap.String("user_id", userID.String()),
		)
		return fmt.Errorf("unsupported websocket event type: %s", event.Type)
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
		s.hub.sendToUser(uid, NewPresenceUpdateEvent(userID.String(), status))
	}

	s.l.Info("ws presence update",
		zap.String("user_id", userID.String()),
		zap.Int("conversation_count", len(convs)),
	)
	return nil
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
