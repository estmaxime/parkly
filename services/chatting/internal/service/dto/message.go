package dto

import (
	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
)

// SentMessage is the outcome of sending a message.
type SentMessage struct {
	Message *aggregate.Message
	// RecipientID is the other participant of the conversation.
	RecipientID uuid.UUID
	// Created is false when the message was stored earlier with the same client_message_id.
	Created bool
}

// ChangedMessage is a message that was edited, deleted or read, and the
// participant who should hear about it.
type ChangedMessage struct {
	Message *aggregate.Message
	// NotifyID is the participant to tell: the recipient for an edit or a
	// delete, the sender for a read.
	NotifyID uuid.UUID
}
