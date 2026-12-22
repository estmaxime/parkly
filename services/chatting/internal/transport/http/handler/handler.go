// Package handler implements the chatting API, the generated
// oapi.StrictServerInterface, on top of the service layer.
package handler

import (
	"context"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/chatting/internal/service/dto"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/http/oapi"
)

// ConversationService starts, reads, lists and deletes conversations.
type ConversationService interface {
	Start(ctx context.Context, callerID, recipientID uuid.UUID) (*aggregate.Conversation, bool, error)
	Get(ctx context.Context, convID, callerID uuid.UUID) (*aggregate.Conversation, error)
	Inbox(ctx context.Context, userID uuid.UUID, limit, offset int) ([]dto.InboxItem, error)
	RemoveFromInbox(ctx context.Context, convID, callerID uuid.UUID) error
	Delete(ctx context.Context, convID, callerID uuid.UUID, asAdmin bool) (*aggregate.Conversation, error)
}

// MessageService lists, sends and deletes messages.
type MessageService interface {
	List(ctx context.Context, convID, callerID uuid.UUID, before *uuid.UUID, limit int) ([]*aggregate.Message, error)
	Send(ctx context.Context, convID, senderID uuid.UUID, content string, clientMessageID *string) (dto.SentMessage, error)
	Delete(ctx context.Context, msgID, senderID uuid.UUID) (dto.ChangedMessage, error)
}

// Realtime tells the participants' chat sockets about changes made over REST
// (the chat socket server).
type Realtime interface {
	NewMessage(msg *aggregate.Message, recipientID uuid.UUID)
	MessageDeleted(msg *aggregate.Message, recipientID uuid.UUID)
	ConversationStarted(conv *aggregate.Conversation)
	ConversationUpdated(conv *aggregate.Conversation)
}

// Handler serves every generated operation of api/openapi.yaml.
type Handler struct {
	conversations ConversationService
	messages      MessageService
	realtime      Realtime
	iceServers    oapi.IceServers
}

var _ oapi.StrictServerInterface = (*Handler)(nil)

// New returns a Handler. turn configures the TURN server handed out by getIceServers.
func New(conversations ConversationService, messages MessageService, realtime Realtime, turn TURNConfig) *Handler {
	return &Handler{
		conversations: conversations,
		messages:      messages,
		realtime:      realtime,
		iceServers:    iceServers(turn),
	}
}
