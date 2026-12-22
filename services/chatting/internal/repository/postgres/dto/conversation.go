// Package dto maps rows of conversations and messages to aggregates.
package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/entity"
)

// ConversationDTO is a row of conversations.
type ConversationDTO struct {
	ID             uuid.UUID
	User1ID        uuid.UUID
	User2ID        uuid.UUID
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAtUser1 *time.Time
	DeletedAtUser2 *time.Time
}

// ScanDest returns the scan targets for the conversation columns, in order.
func (d *ConversationDTO) ScanDest() []any {
	return []any{&d.ID, &d.User1ID, &d.User2ID, &d.CreatedAt, &d.UpdatedAt, &d.DeletedAtUser1, &d.DeletedAtUser2}
}

// ToAggregate returns the row as a Conversation.
func (d *ConversationDTO) ToAggregate() *aggregate.Conversation {
	return &aggregate.Conversation{
		ID:             entity.ConversationID(d.ID),
		User1ID:        entity.UserID(d.User1ID),
		User2ID:        entity.UserID(d.User2ID),
		CreatedAt:      d.CreatedAt,
		UpdatedAt:      d.UpdatedAt,
		DeletedAtUser1: d.DeletedAtUser1,
		DeletedAtUser2: d.DeletedAtUser2,
	}
}
