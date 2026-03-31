package dto

import (
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"time"
)

type BookingFilter struct {
	Status    *entity.BookingStatus
	StartTime *time.Time
	EndTime   *time.Time
	UserID    *entity.UserID
	ParkingID *entity.ParkingID
}
