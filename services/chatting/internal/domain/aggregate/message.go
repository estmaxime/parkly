package aggregate

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/entity"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/errs"
)

// MaxContentLength is the longest message, in characters, once trimmed.
const MaxContentLength = 4000

// timePrecision is the precision Postgres stores timestamps at. Message times
// are cut to it when they are set, so a message reads the same before and after
// it is saved.
const timePrecision = time.Microsecond

// Message is one message of a conversation.
type Message struct {
	ID             entity.MessageID
	ConversationID entity.ConversationID
	SenderID       entity.UserID
	// ClientMessageID is the sender's own id for the message, if they gave one.
	ClientMessageID *string
	Content         string
	Status          entity.MessageStatus
	SentAt          time.Time
	IsEdited        bool
	EditedAt        *time.Time
}

// NewMessage returns a message with content trimmed, or an error from errs
// when the trimmed content is empty or too long.
func NewMessage(convID entity.ConversationID, senderID entity.UserID, content string) (*Message, error) {
	trimmed, err := normalizeContent(content)
	if err != nil {
		return nil, err
	}

	return &Message{
		ID:              entity.NewMessageID(),
		ConversationID:  convID,
		SenderID:        senderID,
		ClientMessageID: nil,
		Content:         trimmed,
		Status:          entity.MessageStatusSent,
		SentAt:          now(),
		IsEdited:        false,
		EditedAt:        nil,
	}, nil
}

// UpdateContent validates and applies an edit to the message.
func (m *Message) UpdateContent(newContent string) error {
	trimmed, err := normalizeContent(newContent)
	if err != nil {
		return err
	}

	editedAt := now()
	m.Content = trimmed
	m.IsEdited = true
	m.EditedAt = &editedAt

	return nil
}

// IsSentBy reports whether the given user is the sender of this message.
func (m *Message) IsSentBy(userID entity.UserID) bool {
	return m.SenderID == userID
}

// now is the current time at the precision Postgres stores.
func now() time.Time {
	return time.Now().Truncate(timePrecision)
}

// normalizeContent trims content and checks its length in characters, as the
// API's maxLength counts them.
func normalizeContent(content string) (string, error) {
	trimmed := strings.TrimSpace(content)

	switch {
	case trimmed == "":
		return "", errs.ErrEmptyMessageContent
	case utf8.RuneCountInString(trimmed) > MaxContentLength:
		return "", errs.ErrMessageContentTooLong
	default:
		return trimmed, nil
	}
}
