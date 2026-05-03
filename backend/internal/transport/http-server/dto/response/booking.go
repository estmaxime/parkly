package response

import (
	"time"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
)

// Booking is the HTTP response DTO for a booking entity.
//
//	@Description	Booking details including parking location and entry access data.
type Booking struct {
	ID         string   `json:"id"`
	ParkingID  string   `json:"parking_id"`
	RenterName *string  `json:"renter_name,omitempty"`
	UserID     string   `json:"user_id"`
	Status     string   `json:"status"`
	StartTime  string   `json:"start_time"`
	EndTime    string   `json:"end_time"`
	TotalPrice float64  `json:"total_price"`
	CreatedAt  string   `json:"created_at"`
	UpdatedAt  string   `json:"updated_at"`
	EntryCode  *string  `json:"entry_code"`
	Latitude   float64  `json:"latitude"`
	Longitude  float64  `json:"longitude"`
}

func BookingFromInfo(info *appdto.BookingInfo) Booking {
	b := info.Booking
	return Booking{
		ID:         b.ID.String(),
		ParkingID:  b.ParkingID.String(),
		RenterName: info.RenterName,
		UserID:     b.UserID.String(),
		Status:     string(b.Status),
		StartTime:  b.StartTime.Format(time.RFC3339),
		EndTime:    b.EndTime.Format(time.RFC3339),
		TotalPrice: b.TotalPrice,
		CreatedAt:  b.CreatedAt.Format(time.RFC3339),
		UpdatedAt:  b.UpdatedAt.Format(time.RFC3339),
		EntryCode:  info.EntryCode,
		Latitude:   info.Latitude,
		Longitude:  info.Longitude,
	}
}

func BookingsFromInfos(infos []*appdto.BookingInfo) []Booking {
	out := make([]Booking, 0, len(infos))
	for _, info := range infos {
		out = append(out, BookingFromInfo(info))
	}
	return out
}
