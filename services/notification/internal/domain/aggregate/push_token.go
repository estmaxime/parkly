package aggregate

import (
	"time"

	"github.com/estmaxime/parkly/services/notification/internal/domain/entity"
	"github.com/google/uuid"
)

type PushToken struct {
	ID            uuid.UUID
	UserID        entity.UserID
	DeviceID      string
	Token         string
	Provider      string
	Platform      string
	AppVersion    *string
	Enabled       bool
	LastSeenAt    time.Time
	LastSuccessAt *time.Time
	LastFailureAt *time.Time
	FailureCount  int
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
