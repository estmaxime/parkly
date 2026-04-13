package ws

type ClientEvent struct {
	Type      string `json:"type"`
	ConvID    string `json:"conversation_id,omitempty"`
	MessageID string `json:"message_id,omitempty"`
	Content   string `json:"content,omitempty"`
	Limit     uint64 `json:"limit,omitempty"`
	Offset    uint64 `json:"offset,omitempty"`
}

type ServerEvent struct {
	Type    string      `json:"type"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}
