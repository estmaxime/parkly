package aggregate

import (
	"strings"
	"time"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/entity"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/errs"
)

const maxContentLength = 4000

type Message struct {
	ID             entity.MessageID
	ConversationID entity.ConversationID
	SenderID       entity.UserID
	Content        string
	Status         entity.MessageStatus
	SentAt         time.Time
	IsEdited       bool
	EditedAt       *time.Time
}

func NewMessage(convID entity.ConversationID, senderID entity.UserID, content string) (*Message, error) {
	if err := validateContent(content); err != nil {
		return nil, err
	}
	return &Message{
		ID:             entity.NewMessageID(),
		ConversationID: convID,
		SenderID:       senderID,
		Content:        content,
		Status:         entity.MessageStatusSent,
		SentAt:         time.Now(),
	}, nil
}

// UpdateContent validates and applies an edit to the message.
func (m *Message) UpdateContent(newContent string) error {
	if err := validateContent(newContent); err != nil {
		return err
	}
	now := time.Now()
	m.Content = newContent
	m.IsEdited = true
	m.EditedAt = &now
	return nil
}

// IsSentBy reports whether the given user is the sender of this message.
func (m *Message) IsSentBy(userID entity.UserID) bool {
	return m.SenderID == userID
}

func validateContent(content string) error {
	trimmed := strings.TrimSpace(content)
	if trimmed == "" {
		return errs.ErrEmptyMessageContent
	}
	if len(trimmed) > maxContentLength {
		return errs.ErrMessageContentTooLong
	}
	return nil
}
