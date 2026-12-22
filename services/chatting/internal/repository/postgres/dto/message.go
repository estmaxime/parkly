package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/entity"
)

// MessageDTO is a row of messages.
type MessageDTO struct {
	ID              uuid.UUID
	ConversationID  uuid.UUID
	SenderID        uuid.UUID
	ClientMessageID *string
	Content         string
	Status          string
	SentAt          time.Time
	IsEdited        bool
	EditedAt        *time.Time
}

// ScanDest returns the scan targets for the message columns, in order.
func (d *MessageDTO) ScanDest() []any {
	return []any{
		&d.ID, &d.ConversationID, &d.SenderID, &d.ClientMessageID,
		&d.Content, &d.Status, &d.SentAt, &d.IsEdited, &d.EditedAt,
	}
}

// ToAggregate returns the row as a Message.
func (d *MessageDTO) ToAggregate() *aggregate.Message {
	return &aggregate.Message{
		ID:              entity.MessageID(d.ID),
		ConversationID:  entity.ConversationID(d.ConversationID),
		SenderID:        entity.UserID(d.SenderID),
		ClientMessageID: d.ClientMessageID,
		Content:         d.Content,
		Status:          entity.MessageStatus(d.Status),
		SentAt:          d.SentAt,
		IsEdited:        d.IsEdited,
		EditedAt:        d.EditedAt,
	}
}

// NullableMessageDTO is a message row from an outer join, where every column may be null.
type NullableMessageDTO struct {
	ID              *uuid.UUID
	ConversationID  *uuid.UUID
	SenderID        *uuid.UUID
	ClientMessageID *string
	Content         *string
	Status          *string
	SentAt          *time.Time
	IsEdited        *bool
	EditedAt        *time.Time
}

// ScanDest returns the scan targets for the message columns, in order.
func (d *NullableMessageDTO) ScanDest() []any {
	return []any{
		&d.ID, &d.ConversationID, &d.SenderID, &d.ClientMessageID,
		&d.Content, &d.Status, &d.SentAt, &d.IsEdited, &d.EditedAt,
	}
}

// ToAggregate returns the row as a Message, or nil when the join found none.
func (d *NullableMessageDTO) ToAggregate() *aggregate.Message {
	if d.ID == nil || d.ConversationID == nil || d.SenderID == nil ||
		d.Content == nil || d.Status == nil || d.SentAt == nil || d.IsEdited == nil {
		return nil
	}

	return &aggregate.Message{
		ID:              entity.MessageID(*d.ID),
		ConversationID:  entity.ConversationID(*d.ConversationID),
		SenderID:        entity.UserID(*d.SenderID),
		ClientMessageID: d.ClientMessageID,
		Content:         *d.Content,
		Status:          entity.MessageStatus(*d.Status),
		SentAt:          *d.SentAt,
		IsEdited:        *d.IsEdited,
		EditedAt:        d.EditedAt,
	}
}
