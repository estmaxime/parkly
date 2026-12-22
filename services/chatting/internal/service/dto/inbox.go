// Package dto holds the read models the service returns besides its aggregates.
package dto

import "github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"

// InboxItem is one conversation of a user's inbox.
type InboxItem struct {
	Conversation *aggregate.Conversation
	// LastMessage is nil while the conversation has no message.
	LastMessage *aggregate.Message
	// UnreadCount counts the other participant's messages the user hasn't read.
	UnreadCount int
}
