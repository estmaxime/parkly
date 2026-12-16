package chat

import (
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/google/uuid"
)

const (
	StatusOffline = "offline"
	StatusOnline  = "online"

	EventPing          = "ping"
	EventSendMessage   = "send_message"
	EventEditMessage   = "edit_message"
	EventDeleteMessage = "delete_message"
	EventMarkRead      = "mark_read"
	EventMarkDelivered = "mark_delivered"
)

type ClientEvent struct {
	Type            string `json:"type"`
	ConvID          string `json:"conversation_id,omitempty"`
	MessageID       string `json:"message_id,omitempty"`
	ClientMessageID string `json:"client_message_id,omitempty"`
	Content         string `json:"content,omitempty"`
	Limit           uint64 `json:"limit,omitempty"`
	Offset          uint64 `json:"offset,omitempty"`
}

type serverEvent struct {
	Type    string      `json:"type"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

func newServerEvent(eventType string, message string, data interface{}) *serverEvent {
	return &serverEvent{
		Type:    eventType,
		Message: message,
		Data:    data,
	}
}

func NewErrorEvent(message string) *serverEvent {
	return newServerEvent("error", message, nil)
}

func NewEditedMessageEvent(msgID uuid.UUID, convID uuid.UUID, newContent string) *serverEvent {
	return newServerEvent("edited_message", "message edited",
		map[string]string{
			"conversation_id": convID.String(),
			"id":              msgID.String(),
			"message_id":      msgID.String(),
			"new_content":     newContent,
		})
}

func NewDeletedMessageEvent(msgID string, convID uuid.UUID) *serverEvent {
	return newServerEvent("deleted_message", "message deleted", map[string]string{
		"conversation_id": convID.String(),
		"id":              msgID,
		"message_id":      msgID,
	})
}

func NewSentMessageEvent(msg *aggregate.Message) *serverEvent {
	sentAt := time.Now().UTC().Format(time.RFC3339Nano)
	if msg != nil {
		sentAt = msg.SentAt.UTC().Format(time.RFC3339Nano)
	}

	data := map[string]string{"sent_at": sentAt}
	if msg != nil {
		data["content"] = msg.Content
		data["conversation_id"] = msg.ConversationID.String()
		data["id"] = msg.ID.String()
		data["message_id"] = msg.ID.String()
		data["sender_id"] = msg.SenderID.String()
	}

	return newServerEvent("new_message", "new message sent", data)
}

func NewMarkedReadEvent(msgID string, convID uuid.UUID, readerID uuid.UUID) *serverEvent {
	return newServerEvent("marked_read", "message marked as read", map[string]string{
		"conversation_id": convID.String(),
		"id":              msgID,
		"message_id":      msgID,
		"reader_id":       readerID.String(),
	})
}

func NewMarkedDeliveredEvent(msgID string) *serverEvent {
	return newServerEvent("marked_delivered", "message marked as delivered", map[string]string{"id": msgID})
}

func NewConversationUpdatedEvent(convID string) *serverEvent {
	return newServerEvent("conversation_updated", "conversation updated", map[string]string{
		"conversation_id": convID,
	})
}

func NewPresenceUpdateEvent(userID string, status string) *serverEvent {
	return newServerEvent("presence_update", "user presence updated",
		map[string]interface{}{"user_id": userID, "status": status})
}
