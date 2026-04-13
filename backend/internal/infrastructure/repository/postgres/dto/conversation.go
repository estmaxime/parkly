package dto

import (
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/google/uuid"
)

type ConversationDTO struct {
	ID        uuid.UUID
	User1ID   uuid.UUID
	User2ID   uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (d *ConversationDTO) ScanDest() []any {
	return []any{&d.ID, &d.User1ID, &d.User2ID, &d.CreatedAt, &d.UpdatedAt}
}

func (d *ConversationDTO) ToAggregate() *aggregate.Conversation {
	return &aggregate.Conversation{
		ID:        entity.ConversationID(d.ID),
		User1ID:   entity.UserID(d.User1ID),
		User2ID:   entity.UserID(d.User2ID),
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
}
