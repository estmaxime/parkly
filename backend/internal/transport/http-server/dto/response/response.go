package response

import (
	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/application/helpers"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"time"
)

type Response struct {
	Message  string      `json:"message"`
	Attached interface{} `json:"attached,omitempty"`
	Error    error       `json:"error,omitempty"`
}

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

func ExploreItemsFromService(items []helpers.ExploreItem) []ExploreParkingItemResponse {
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

func ParkingFromEntity(p *entities.Parking) ParkingResponse {
	return ParkingResponse{
		ID:                          p.ID.String(),
		OwnerID:                     p.OwnerID.String(),
		Title:                       p.Title,
		Description:                 p.Description,
		Address:                     p.Address,
		Latitude:                    p.Latitude,
		Longitude:                   p.Longitude,
		SpotType:                    string(p.SpotType),
		MaxVehicleSize:              string(p.MaxVehicleSize),
		HourlyRate:                  p.HourlyRate,
		DailyRate:                   p.DailyRate,
		MinimumBookingDurationHours: p.MinimumBookingDurationHours,
		Rating:                      p.Rating,
		TotalBookings:               p.TotalBookings,
		EntryInstructions:           p.EntryInstructions,
		NoOvernightParking:          p.NoOvernightParking,
		OvernightRemovalTime:        p.OvernightRemovalTime,
		RequiresCallBeforeArrival:   p.RequiresCallBeforeArrival,
		CallBeforeArrivalMinutes:    p.CallBeforeArrivalMinutes,
		RequiresEntryCode:           p.RequiresEntryCode,
		EntryCode:                   p.EntryCode,
		CreatedAt:                   p.CreatedAt.Format(time.RFC3339),
		UpdatedAt:                   p.UpdatedAt.Format(time.RFC3339),
	}
}

func ParkingsFromEntities(parkings []*entities.Parking) []ParkingResponse {
	resp := make([]ParkingResponse, 0, len(parkings))
	for _, parking := range parkings {
		resp = append(resp, ParkingFromEntity(parking))
	}
	return resp
}

func ParkingDetailsFromService(details *application.ParkingDetails) *ParkingDetailsResponse {
	if details == nil || details.Parking == nil {
		return nil
	}

	photos := make([]ParkingPhotoResponse, 0, len(details.Photos))
	for _, photo := range details.Photos {
		photos = append(photos, ParkingPhotoResponse{
			ID:        photo.ID.String(),
			ParkingID: photo.ParkingID.String(),
			Image:     photo.Image,
			IsCover:   photo.IsCover,
			SortOrder: photo.SortOrder,
		})
	}

	reviews := make([]ReviewResponse, 0, len(details.Reviews))
	for _, review := range details.Reviews {
		reviews = append(reviews, ReviewResponse{
			ID:              review.ID.String(),
			ParkingID:       review.ParkingID.String(),
			UserID:          review.UserID.String(),
			Rating:          review.Rating,
			ReviewText:      review.ReviewText,
			EasyAccess:      review.EasyAccess,
			Safe:            review.Safe,
			AccurateListing: review.AccurateListing,
			GreatHost:       review.GreatHost,
			Clean:           review.Clean,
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
