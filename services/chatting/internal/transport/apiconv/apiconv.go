// Package apiconv turns the service's aggregates into the API's generated
// types, for the REST handlers and the sockets alike.
package apiconv

import (
	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/chatting/internal/transport/http/oapi"
)

// Message returns msg as the API's Message.
func Message(msg *aggregate.Message) oapi.Message {
	return oapi.Message{
		Id:             msg.ID.UUID(),
		ConversationId: msg.ConversationID.UUID(),
		SenderId:       msg.SenderID.UUID(),
		Content:        msg.Content,
		Status:         oapi.MessageStatus(msg.Status),
		SentAt:         msg.SentAt,
		EditedAt:       msg.EditedAt,
	}
}

// Messages returns msgs as the API's Messages, in the same order.
func Messages(msgs []*aggregate.Message) []oapi.Message {
	out := make([]oapi.Message, 0, len(msgs))
	for _, msg := range msgs {
		out = append(out, Message(msg))
	}

	return out
}

// Conversation returns conv as the API's Conversation.
func Conversation(conv *aggregate.Conversation) oapi.Conversation {
	return oapi.Conversation{
		Id:             conv.ID.UUID(),
		ParticipantIds: []uuid.UUID{conv.User1ID.UUID(), conv.User2ID.UUID()},
		CreatedAt:      conv.CreatedAt,
		UpdatedAt:      conv.UpdatedAt,
	}
}

// MessageRef returns the conversation and id of msg.
func MessageRef(msg *aggregate.Message) oapi.ChatMessageRef {
	return oapi.ChatMessageRef{
		ConversationId: msg.ConversationID.UUID(),
		MessageId:      msg.ID.UUID(),
	}
}
