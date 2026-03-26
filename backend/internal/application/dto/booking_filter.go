package dto

import (
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"time"
)

type BookingFilter struct {
	Status    *entities.BookingStatus
	StartTime *time.Time
	EndTime   *time.Time
	UserID    *entities.UserID
	ParkingID *entities.ParkingID
}
