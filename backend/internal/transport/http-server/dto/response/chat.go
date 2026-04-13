package response

import (
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
)

type Conversation struct {
	ID        string    `json:"id"`
	User1ID   string    `json:"user1_id"`
	User2ID   string    `json:"user2_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Message struct {
	ID             string     `json:"id"`
	ConversationID string     `json:"conversation_id"`
	SenderID       string     `json:"sender_id"`
	Content        string     `json:"content"`
	Status         string     `json:"status"`
	SentAt         time.Time  `json:"sent_at"`
	IsEdited       bool       `json:"is_edited"`
	EditedAt       *time.Time `json:"edited_at,omitempty"`
}

type ConversationDetails struct {
	Conversation Conversation `json:"conversation"`
	Messages     []Message    `json:"messages"`
}

func ConversationFromEntity(conv *aggregate.Conversation) Conversation {
	return Conversation{
		ID:        conv.ID.String(),
		User1ID:   conv.User1ID.String(),
		User2ID:   conv.User2ID.String(),
		CreatedAt: conv.CreatedAt,
		UpdatedAt: conv.UpdatedAt,
	}
}

func ConversationsFromEntities(convs []*aggregate.Conversation) []Conversation {
	out := make([]Conversation, 0, len(convs))
	for _, conv := range convs {
		out = append(out, ConversationFromEntity(conv))
	}
	return out
}

func MessageFromEntity(msg *aggregate.Message) Message {
	return Message{
		ID:             msg.ID.String(),
		ConversationID: msg.ConversationID.String(),
		SenderID:       msg.SenderID.String(),
		Content:        msg.Content,
		Status:         string(msg.Status),
		SentAt:         msg.SentAt,
		IsEdited:       msg.IsEdited,
		EditedAt:       msg.EditedAt,
	}
}

func MessagesFromEntities(msgs []*aggregate.Message) []Message {
	out := make([]Message, 0, len(msgs))
	for _, msg := range msgs {
		out = append(out, MessageFromEntity(msg))
	}
	return out
}

func ConversationDetailsFromEntities(conv *aggregate.Conversation, msgs []*aggregate.Message) ConversationDetails {
	return ConversationDetails{
		Conversation: ConversationFromEntity(conv),
		Messages:     MessagesFromEntities(msgs),
	}
}
