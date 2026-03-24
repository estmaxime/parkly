package response

import (
	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/google/uuid"
	"time"
)

type ExploreParkingItemResponse struct {
	ID             string  `json:"id"`
	Title          string  `json:"title"`
	AddressShort   string  `json:"address_short"`
	Lat            float64 `json:"lat"`
	Lng            float64 `json:"lng"`
	PriceFrom      float64 `json:"price_from"`
	PricingMode    string  `json:"pricing_mode"`
	RatingAvg      float64 `json:"rating_avg"`
	RatingCount    int     `json:"rating_count"`
	DistanceMeters float64 `json:"distance_meters"`
	CoverPhotoID   *string `json:"cover_photo_id,omitempty"`
}

func ExploreItemsFromService(items []dto.ExploreItem) []ExploreParkingItemResponse {
	resp := make([]ExploreParkingItemResponse, 0, len(items))
	for _, item := range items {
		var coverPhotoID *string
		if item.CoverPhotoID != nil {
			id := item.CoverPhotoID.String()
			coverPhotoID = &id
		}

		resp = append(resp, ExploreParkingItemResponse{
			ID:             item.ID.String(),
			Title:          item.Title,
			AddressShort:   item.AddressShort,
			Lat:            item.Lat,
			Lng:            item.Lng,
			PriceFrom:      item.PriceFrom,
			PricingMode:    item.PricingMode,
			RatingAvg:      item.RatingAvg,
			RatingCount:    item.RatingCount,
			DistanceMeters: item.DistanceMeters,
			CoverPhotoID:   coverPhotoID,
		})
	}
	return resp
}

func ParkingDetailsFromService(details *dto.ParkingDetails) *ParkingDetailsResponse {
	if details == nil || details.Parking == nil {
		return nil
	}

	photos := make([]ParkingPhotoResponse, 0, len(details.Photos))
	for _, photo := range details.Photos {
		photos = append(photos, ParkingPhotoResponse{
			ID:        photo.ID.String(),
			ParkingID: uuid.UUID(photo.ParkingID).String(),
			Image:     photo.Image,
			IsCover:   photo.IsCover,
			SortOrder: photo.SortOrder,
		})
	}

	reviews := make([]ReviewResponse, 0, len(details.Reviews))
	for _, review := range details.Reviews {
		reviews = append(reviews, ReviewResponse{
			ID:              uuid.UUID(review.ID).String(),
			ParkingID:       uuid.UUID(review.ParkingID).String(),
			UserID:          uuid.UUID(review.UserID).String(),
			Rating:          review.Rating,
			ReviewText:      review.Description,
			EasyAccess:      review.Perks.EasyAccess,
			Safe:            review.Perks.Safe,
			AccurateListing: review.Perks.AccurateListing,
			GreatHost:       review.Perks.GreatHost,
			Clean:           review.Perks.Clean,
			CreatedAt:       review.CreatedAt.Format(time.RFC3339),
			UpdatedAt:       review.UpdatedAt.Format(time.RFC3339),
		})
	}

	return &ParkingDetailsResponse{
		Parking:     ParkingFromEntity(details.Parking),
		Photos:      photos,
		Reviews:     reviews,
		RatingAvg:   details.RatingAvg,
		RatingCount: details.RatingCount,
	}
}
