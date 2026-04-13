package request

type CreateConversation struct {
	RecipientID string `json:"recipient_id" validate:"required,uuid"`
}

type SendMessage struct {
	Content string `json:"content" validate:"required,max=4000"`
}

type GetInbox struct {
	Limit  uint64 `query:"limit"`
	Offset uint64 `query:"offset"`
}

type GetConversationMessages struct {
	Limit  uint64 `query:"limit"`
	Offset uint64 `query:"offset"`
}
