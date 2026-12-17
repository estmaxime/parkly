package entity

import "github.com/google/uuid"

type (
	UserID         uuid.UUID
	ConversationID uuid.UUID
	MessageID      uuid.UUID
)

func NewUserID() UserID {
	return UserID(uuid.New())
}

func NewUserIDFromString(s string) (UserID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return UserID(uuid.Nil), err
	}
	return UserID(id), nil
}

func (u UserID) String() string {
	return uuid.UUID(u).String()
}

func (u UserID) UUID() uuid.UUID {
	return uuid.UUID(u)
}

func NewConversationID() ConversationID {
	return ConversationID(uuid.New())
}

func NewConversationIDFromString(s string) (ConversationID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return ConversationID(uuid.Nil), err
	}
	return ConversationID(id), nil
}

func (c ConversationID) String() string {
	return uuid.UUID(c).String()
}

func (c ConversationID) UUID() uuid.UUID {
	return uuid.UUID(c)
}

func NewMessageID() MessageID {
	return MessageID(uuid.New())
}

func NewMessageIDFromString(s string) (MessageID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return MessageID(uuid.Nil), err
	}
	return MessageID(id), nil
}

func (m MessageID) String() string {
	return uuid.UUID(m).String()
}

func (m MessageID) UUID() uuid.UUID {
	return uuid.UUID(m)
}
