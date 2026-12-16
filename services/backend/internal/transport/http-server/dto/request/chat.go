package request

type CreateConversation struct {
	RecipientID string `json:"recipient_id" validate:"required,uuid"`
}

type SendMessage struct {
	ConversationID string `param:"conversation_id" validate:"required,uuid"`
	Content        string `json:"content"          validate:"required,max=4000"`
}

type GetInbox struct {
	Limit  uint64 `query:"limit"  validate:"omitempty,gte=1"`
	Offset uint64 `query:"offset" validate:"omitempty,gte=0"`
}

type GetConversationMessages struct {
	ConversationID string `param:"conversation_id" validate:"required,uuid"`
	Limit          uint64 `query:"limit"           validate:"omitempty,gte=1"`
	Offset         uint64 `query:"offset"          validate:"omitempty,gte=0"`
}

type ConversationParam struct {
	ConversationID string `param:"conversation_id" validate:"required,uuid"`
}

type MessageParam struct {
	MessageID string `param:"message_id" validate:"required,uuid"`
}
