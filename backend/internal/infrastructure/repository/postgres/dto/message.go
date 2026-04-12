package dto

import (
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/google/uuid"
)

type MessageDTO struct {
	ID             uuid.UUID
	ConversationID uuid.UUID
	SenderID       uuid.UUID
	Content        string
	Status         string
	SentAt         time.Time
	IsEdited       bool
	EditedAt       *time.Time
}

func (d *MessageDTO) ScanDest() []any {
	return []any{
		&d.ID, &d.ConversationID, &d.SenderID,
		&d.Content, &d.Status, &d.SentAt,
		&d.IsEdited, &d.EditedAt,
	}
}

func (d *MessageDTO) ToAggregate() *aggregate.Message {
	return &aggregate.Message{
		ID:             entity.MessageID(d.ID),
		ConversationID: entity.ConversationID(d.ConversationID),
		SenderID:       entity.UserID(d.SenderID),
		Content:        d.Content,
		Status:         entity.MessageStatus(d.Status),
		SentAt:         d.SentAt,
		IsEdited:       d.IsEdited,
		EditedAt:       d.EditedAt,
	}
}
