// Package chat serves the chat WebSocket, /v1/chat/ws: it turns client frames
// (api/openapi.yaml's ChatClientFrame) into service calls and pushes
// ChatServerFrame frames to the participants, for changes made over the socket
// and over REST alike.
package chat

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/logger"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/chatting/internal/service/dto"
	"github.com/estmaxime/parkly/services/chatting/internal/service/errs"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/ws/session"
)

// errNoCaller means the socket route ran without its JWTAuthFromQuery middleware.
var errNoCaller = echo.NewHTTPError(http.StatusUnauthorized, "Sign in to do this.")

// ConversationService tells who shares a conversation with a user.
type ConversationService interface {
	PartnerIDs(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error)
}

// MessageService sends and changes messages.
type MessageService interface {
	Send(ctx context.Context, convID, senderID uuid.UUID, content string, clientMessageID *string) (dto.SentMessage, error)
	Edit(ctx context.Context, msgID, senderID uuid.UUID, content string) (dto.ChangedMessage, error)
	Delete(ctx context.Context, msgID, senderID uuid.UUID) (dto.ChangedMessage, error)
	MarkRead(ctx context.Context, msgID, readerID uuid.UUID) (dto.ChangedMessage, error)
	MarkDelivered(ctx context.Context, msgID uuid.UUID) error
}

// Server serves the chat socket. Its NewMessage, MessageDeleted,
// ConversationStarted and ConversationUpdated push the changes made over REST.
type Server struct {
	hub           *session.Hub
	frames        *session.FrameValidator
	conversations ConversationService
	messages      MessageService
	l             *zap.Logger
}

// NewServer returns a Server; spec is the service's API spec, whose
// ChatClientFrame schemas check every client frame.
func NewServer(l *zap.Logger, spec *openapi3.T, conversations ConversationService, messages MessageService) (*Server, error) {
	frames, err := session.NewFrameValidator(spec, "ChatClientFrame")
	if err != nil {
		return nil, fmt.Errorf("chat frames: %w", err)
	}

	return &Server{
		hub:           session.NewHub("chat", l),
		frames:        frames,
		conversations: conversations,
		messages:      messages,
		l:             l.With(zap.String("socket", "chat")),
	}, nil
}

// Handle upgrades GET /v1/chat/ws for the signed-in user and serves the
// socket until it closes. JWTAuthFromQuery must run first.
func (s *Server) Handle(c echo.Context) error {
	userID, ok := auth.UserIDFromContext(c.Request().Context())
	if !ok {
		return errNoCaller
	}

	return s.hub.Serve(c, userID, session.Handlers{
		Opened:   s.opened,
		Received: s.received,
		Closed:   s.closed,
	})
}

// Shutdown closes every chat socket.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.hub.Shutdown(ctx) //nolint:wrapcheck // the closer names the step
}

// NewMessage pushes new_message to the recipient. Once it reached their
// socket, the message is marked delivered and its sender gets marked_delivered.
func (s *Server) NewMessage(msg *aggregate.Message, recipientID uuid.UUID) {
	s.hub.Send(recipientID, newMessageFrame(msg), func(ctx context.Context) {
		err := s.messages.MarkDelivered(ctx, msg.ID.UUID())

		switch {
		case err == nil:
			s.hub.Send(msg.SenderID.UUID(), markedDeliveredFrame(msg), nil)
		case errors.Is(err, errs.ErrorMessageNotFound):
			// Already read, or deleted, in the meantime: nothing to report.
		default:
			s.log(ctx).Error("mark message delivered", zap.String("message_id", msg.ID.String()), zap.Error(err))
		}
	})
}

// MessageDeleted pushes deleted_message to the recipient.
func (s *Server) MessageDeleted(msg *aggregate.Message, recipientID uuid.UUID) {
	s.hub.Send(recipientID, deletedMessageFrame(msg), nil)
}

// ConversationStarted tells both participants about the conversation, and
// each one whether the other is online: presence snapshots sent on connect
// only cover conversations that existed then.
func (s *Server) ConversationStarted(conv *aggregate.Conversation) {
	user1, user2 := conv.User1ID.UUID(), conv.User2ID.UUID()

	s.hub.Send(user1, presenceFrame(user2, s.hub.IsOnline(user2)), nil)
	s.hub.Send(user2, presenceFrame(user1, s.hub.IsOnline(user1)), nil)
	s.ConversationUpdated(conv)
}

// ConversationUpdated tells both participants to refetch the conversation.
func (s *Server) ConversationUpdated(conv *aggregate.Conversation) {
	s.hub.Send(conv.User1ID.UUID(), conversationUpdatedFrame(conv.ID.UUID()), nil)
	s.hub.Send(conv.User2ID.UUID(), conversationUpdatedFrame(conv.ID.UUID()), nil)
}

// opened tells the user's partners they are online, and the user which of
// their partners already are.
func (s *Server) opened(ctx context.Context, userID uuid.UUID) {
	partners := s.partners(ctx, userID)

	for _, partnerID := range partners {
		s.hub.Send(partnerID, presenceFrame(userID, true), nil)

		if s.hub.IsOnline(partnerID) {
			s.hub.Send(userID, presenceFrame(partnerID, true), nil)
		}
	}
}

// closed tells the user's partners they went offline.
func (s *Server) closed(ctx context.Context, userID uuid.UUID) {
	for _, partnerID := range s.partners(ctx, userID) {
		s.hub.Send(partnerID, presenceFrame(userID, false), nil)
	}
}

func (s *Server) partners(ctx context.Context, userID uuid.UUID) []uuid.UUID {
	partners, err := s.conversations.PartnerIDs(ctx, userID)
	if err != nil {
		s.log(ctx).Error("list conversation partners for presence", zap.String("user_id", userID.String()), zap.Error(err))

		return nil
	}

	return partners
}

// log returns the logger of the socket's request, or the server's own outside one.
func (s *Server) log(ctx context.Context) *zap.Logger {
	if l, ok := logger.FromCtx(ctx); ok {
		return l.With(zap.String("socket", "chat"))
	}

	return s.l
}
