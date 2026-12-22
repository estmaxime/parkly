package aggregate

import (
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/notification/internal/domain/entity"
)

// PushToken is one device registered to get pushes, with its delivery record.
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
