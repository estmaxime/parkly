package response

import (
	"math"

	"github.com/PureTeamLead/parkly/internal/application/dto"
)

type ExploreParking struct {
	ID                  string   `json:"id"`
	Title               string   `json:"title"`
	Address             string   `json:"address_short"`
	Lat                 float64  `json:"lat"`
	Lng                 float64  `json:"lng"`
	CoverPhotoID        *string  `json:"cover_photo_id,omitempty"`
	Daily               *float64 `json:"daily,omitempty"`
	Hourly              *float64 `json:"hourly,omitempty"`
	MinimumBookingHours int      `json:"minimum_booking_duration_hours"`
	RatingAvg           float64  `json:"rating_avg"`
	RatingCount         int      `json:"rating_count"`
	TotalBookings       int      `json:"total_bookings"`
	DistanceKM          float64  `json:"distance_km"`
}

func ExploreParkingFromService(item *dto.ExploreParking) *ExploreParking {
	if item == nil {
		return nil
	}

	return &ExploreParking{
		ID:                  item.ID,
		Title:               item.Title,
		Address:             item.Address,
		Lat:                 item.Lat,
		Lng:                 item.Lng,
		CoverPhotoID:        item.CoverPhotoID,
		Daily:               item.Price.DailyRate,
		Hourly:              item.Price.HourlyRate,
		MinimumBookingHours: item.Price.MinimumBookingDurationHours,
		RatingAvg:           item.Stats.RatingAvg,
		RatingCount:         item.Stats.RatingCount,
		TotalBookings:       item.Stats.TotalBookings,
		DistanceKM:          math.Round(item.DistanceToKM*10000) / 10000,
	}
}

func ExploreItemsFromService(items []*dto.ExploreParking) []*ExploreParking {
	resp := make([]*ExploreParking, 0, len(items))
	for i := range items {
		resp = append(resp, ExploreParkingFromService(items[i]))
	}
	return resp
}
