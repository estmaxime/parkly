package aggregate

import (
	"time"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/entity"
)

type Conversation struct {
	ID        entity.ConversationID
	User1ID   entity.UserID
	User2ID   entity.UserID
	CreatedAt time.Time
	UpdatedAt time.Time
}

// IsParticipant reports whether the given user belongs to this conversation.
func (c *Conversation) IsParticipant(userID entity.UserID) bool {
	return c.User1ID == userID || c.User2ID == userID
}

// OtherParticipant returns the ID of the other user in the conversation.
// Assumes the caller is a valid participant; call IsParticipant first.
func (c *Conversation) OtherParticipant(userID entity.UserID) entity.UserID {
	if c.User1ID == userID {
		return c.User2ID
	}
	return c.User1ID
}
