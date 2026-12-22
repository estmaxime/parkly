// Package aggregate holds the chatting service's aggregates.
package aggregate

import (
	"time"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/entity"
)

// Conversation is the one conversation between two users. User1ID sorts
// before User2ID, so a pair has a single row.
type Conversation struct {
	ID        entity.ConversationID
	User1ID   entity.UserID
	User2ID   entity.UserID
	CreatedAt time.Time
	// UpdatedAt is when the last message was sent.
	UpdatedAt time.Time
	// DeletedAtUser1 and DeletedAtUser2 are when each user removed the
	// conversation from their inbox; nil while it is in it.
	DeletedAtUser1 *time.Time
	DeletedAtUser2 *time.Time
}

// IsParticipant reports whether the given user belongs to this conversation.
func (c *Conversation) IsParticipant(userID entity.UserID) bool {
	return c.User1ID == userID || c.User2ID == userID
}

// InInboxOf reports whether userID takes part in the conversation and hasn't
// removed it from their inbox.
func (c *Conversation) InInboxOf(userID entity.UserID) bool {
	switch userID {
	case c.User1ID:
		return c.DeletedAtUser1 == nil
	case c.User2ID:
		return c.DeletedAtUser2 == nil
	default:
		return false
	}
}

// OtherParticipant returns the ID of the other user in the conversation.
// Assumes the caller is a valid participant; call IsParticipant first.
func (c *Conversation) OtherParticipant(userID entity.UserID) entity.UserID {
	if c.User1ID == userID {
		return c.User2ID
	}

	return c.User1ID
}
