package response

import (
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
)

type ReviewResponse struct {
	ID              string  `json:"id"`
	ParkingID       string  `json:"parking_id"`
	UserID          string  `json:"user_id"`
	Rating          int     `json:"rating"`
	ReviewText      *string `json:"review_text,omitempty"`
	EasyAccess      bool    `json:"easy_access"`
	Safe            bool    `json:"safe"`
	AccurateListing bool    `json:"accurate_listing"`
	GreatHost       bool    `json:"great_host"`
	Clean           bool    `json:"clean"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}

func ReviewFromEntity(r *aggregate.Review) ReviewResponse {
	return ReviewResponse{
		ID:              r.ID.String(),
		ParkingID:       r.ParkingID.String(),
		UserID:          r.UserID.String(),
		Rating:          r.Rating,
		ReviewText:      r.Description,
		EasyAccess:      r.Perks.EasyAccess,
		Safe:            r.Perks.Safe,
		AccurateListing: r.Perks.AccurateListing,
		GreatHost:       r.Perks.GreatHost,
		Clean:           r.Perks.Clean,
		CreatedAt:       r.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       r.UpdatedAt.Format(time.RFC3339),
	}
}

func ReviewsFromEntities(reviews []*aggregate.Review) []ReviewResponse {
	out := make([]ReviewResponse, 0, len(reviews))
	for _, r := range reviews {
		out = append(out, ReviewFromEntity(r))
	}
	return out
}
