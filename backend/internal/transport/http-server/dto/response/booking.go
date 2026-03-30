package response

import (
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
)

type Booking struct {
	ID         string  `json:"id"`
	ParkingID  string  `json:"parking_id"`
	UserID     string  `json:"user_id"`
	Status     string  `json:"status"`
	StartTime  string  `json:"start_time"`
	EndTime    string  `json:"end_time"`
	TotalPrice float64 `json:"total_price"`
	CreatedAt  string  `json:"created_at"`
	UpdatedAt  string  `json:"updated_at"`
}

func BookingFromEntity(b *aggregates.Booking) Booking {
	return Booking{
		ID:         b.ID.String(),
		ParkingID:  b.ParkingID.String(),
		UserID:     b.UserID.String(),
		Status:     string(b.Status),
		StartTime:  b.StartTime.Format(time.RFC3339),
		EndTime:    b.EndTime.Format(time.RFC3339),
		TotalPrice: b.TotalPrice,
		CreatedAt:  b.CreatedAt.Format(time.RFC3339),
		UpdatedAt:  b.UpdatedAt.Format(time.RFC3339),
	}
}

func BookingsFromEntities(bookings []*aggregates.Booking) []Booking {
	out := make([]Booking, 0, len(bookings))
	for _, booking := range bookings {
		out = append(out, BookingFromEntity(booking))
	}
	return out
}
