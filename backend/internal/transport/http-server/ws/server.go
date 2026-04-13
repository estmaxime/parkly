package ws

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/infrastructure/token"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"golang.org/x/net/websocket"
)

// MessageService is the subset of the message application service used by the WS endpoint.
type MessageService interface {
	SendMessage(ctx context.Context, convID, senderID uuid.UUID, content string) (*aggregate.Message, error)
	GetMessages(ctx context.Context, convID, requesterID uuid.UUID, limit, offset uint64) ([]*aggregate.Message, error)
	MarkConversationRead(ctx context.Context, convID, readerID uuid.UUID) error
	MarkDelivered(ctx context.Context, msgID uuid.UUID) error
}

// Server is the public WebSocket lifecycle manager.
// It owns the hub and exposes the WS endpoint via InitEndpoint.
type Server struct {
	hub        *hub
	msgSvc     MessageService
	signingKey []byte
	l          *zap.Logger
}

func NewServer(l *zap.Logger, signingKey []byte, msgSvc MessageService) *Server {
	return &Server{
		hub:        newHub(l),
		msgSvc:     msgSvc,
		signingKey: signingKey,
		l:          l,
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
func (s *Server) SendToUser(userID string, event ServerEvent) {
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
			defer func() {
				conn.Close()
				s.hub.disconnect(userID.String())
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
					s.hub.sendToUser(userID.String(), ServerEvent{Type: "error", Message: err.Error()})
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
	case "ping":
		s.hub.sendToUser(userID.String(), ServerEvent{
			Type: "pong",
			Data: map[string]string{"at": time.Now().UTC().Format(time.RFC3339Nano)},
		})
		return nil

	case "send_message":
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
		logging.Info("ws message sent",
			zap.String("user_id", userID.String()),
			zap.String("conversation_id", convID.String()),
			zap.String("message_id", msg.ID.String()),
		)
		s.hub.sendToUser(userID.String(), ServerEvent{Type: "message_sent", Data: response.MessageFromEntity(msg)})
		return nil

	case "get_messages":
		convID, err := parseWSUUID(event.ConvID, "conversation_id")
		if err != nil {
			return err
		}
		messages, err := s.msgSvc.GetMessages(ctx, convID, userID, event.Limit, event.Offset)
		if err != nil {
			return err
		}
		logging.Info("ws messages fetched",
			zap.String("user_id", userID.String()),
			zap.String("conversation_id", convID.String()),
			zap.Int("count", len(messages)),
		)
		s.hub.sendToUser(userID.String(), ServerEvent{Type: "messages", Data: response.MessagesFromEntities(messages)})
		return nil

	case "mark_read":
		convID, err := parseWSUUID(event.ConvID, "conversation_id")
		if err != nil {
			return err
		}
		if err = s.msgSvc.MarkConversationRead(ctx, convID, userID); err != nil {
			return err
		}
		logging.Info("ws conversation marked read",
			zap.String("user_id", userID.String()),
			zap.String("conversation_id", convID.String()),
		)
		s.hub.sendToUser(userID.String(), ServerEvent{
			Type: "marked_read",
			Data: map[string]string{"conversation_id": convID.String()},
		})
		return nil

	case "mark_delivered":
		msgID, err := parseWSUUID(event.MessageID, "message_id")
		if err != nil {
			return err
		}
		if err = s.msgSvc.MarkDelivered(ctx, msgID); err != nil {
			return err
		}
		logging.Info("ws message marked delivered",
			zap.String("user_id", userID.String()),
			zap.String("message_id", msgID.String()),
		)
		s.hub.sendToUser(userID.String(), ServerEvent{
			Type: "marked_delivered",
			Data: map[string]string{"message_id": msgID.String()},
		})
		return nil

	default:
		logging.Warn("ws unsupported event type",
			zap.String("type", event.Type),
			zap.String("user_id", userID.String()),
		)
		return fmt.Errorf("unsupported websocket event type: %s", event.Type)
	}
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
