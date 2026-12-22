// Package entity holds the chatting service's value objects.
package entity

import (
	"fmt"

	"github.com/google/uuid"
)

type (
	// UserID is a user service id.
	UserID uuid.UUID
	// ConversationID identifies a conversation.
	ConversationID uuid.UUID
	// MessageID identifies a message.
	MessageID uuid.UUID
)

// NewUserID returns a new UserID, a UUIDv7.
func NewUserID() UserID {
	return UserID(uuid.Must(uuid.NewV7()))
}

// NewUserIDFromString parses s as a UserID.
func NewUserIDFromString(s string) (UserID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return UserID(uuid.Nil), fmt.Errorf("parse user id: %w", err)
	}

	return UserID(id), nil
}

// String returns the canonical form of the id.
func (u UserID) String() string {
	return uuid.UUID(u).String()
}

// UUID returns the id as a uuid.UUID.
func (u UserID) UUID() uuid.UUID {
	return uuid.UUID(u)
}

// NewConversationID returns a new ConversationID, a UUIDv7.
func NewConversationID() ConversationID {
	return ConversationID(uuid.Must(uuid.NewV7()))
}

// NewConversationIDFromString parses s as a ConversationID.
func NewConversationIDFromString(s string) (ConversationID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return ConversationID(uuid.Nil), fmt.Errorf("parse conversation id: %w", err)
	}

	return ConversationID(id), nil
}

// String returns the canonical form of the id.
func (c ConversationID) String() string {
	return uuid.UUID(c).String()
}

// UUID returns the id as a uuid.UUID.
func (c ConversationID) UUID() uuid.UUID {
	return uuid.UUID(c)
}

// NewMessageID returns a new MessageID, a UUIDv7.
func NewMessageID() MessageID {
	return MessageID(uuid.Must(uuid.NewV7()))
}

// NewMessageIDFromString parses s as a MessageID.
func NewMessageIDFromString(s string) (MessageID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return MessageID(uuid.Nil), fmt.Errorf("parse message id: %w", err)
	}

	return MessageID(id), nil
}

// String returns the canonical form of the id.
func (m MessageID) String() string {
	return uuid.UUID(m).String()
}

// UUID returns the id as a uuid.UUID.
func (m MessageID) UUID() uuid.UUID {
	return uuid.UUID(m)
}
