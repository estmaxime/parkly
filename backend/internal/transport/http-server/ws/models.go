package ws

import "github.com/google/uuid"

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
	Type      string `json:"type"`
	ConvID    string `json:"conversation_id,omitempty"`
	MessageID string `json:"message_id,omitempty"`
	Content   string `json:"content,omitempty"`
	Limit     uint64 `json:"limit,omitempty"`
	Offset    uint64 `json:"offset,omitempty"`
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

func NewEditedMessageEvent(msgID uuid.UUID, newContent string) *serverEvent {
	return newServerEvent("edited_message", "message edited",
		map[string]string{"new_content": newContent, "id": msgID.String()})
}

func NewDeletedMessageEvent(msgID string) *serverEvent {
	return newServerEvent("deleted_message", "message deleted", map[string]string{"id": msgID})
}

func NewSentMessageEvent(msgID uuid.UUID, content string) *serverEvent {
	return newServerEvent("new_message", "new message sent",
		map[string]string{"id": msgID.String(), "content": content})
}

func NewMarkedReadEvent(msgID string) *serverEvent {
	return newServerEvent("marked_read", "message marked as read", map[string]string{"id": msgID})
}

func NewMarkedDeliveredEvent(msgID string) *serverEvent {
	return newServerEvent("marked_delivered", "message marked as delivered", map[string]string{"id": msgID})
}

func NewPresenceUpdateEvent(userID string, status string) *serverEvent {
	return newServerEvent("presence_update", "user presence updated",
		map[string]interface{}{"user_id": userID, "status": status})
}
