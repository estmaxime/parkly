package response

import (
	"time"

	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/application/helpers"
	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"github.com/google/uuid"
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

func ParkingFromEntity(p *aggregates.Parking) ParkingResponse {
	pr := ParkingResponse{
		ID:                          uuid.UUID(p.ID).String(),
		OwnerID:                     uuid.UUID(p.OwnerID).String(),
		Title:                       p.Title,
		Description:                 p.Description,
		SpotType:                    string(p.SpotType),
		MaxVehicleSize:              string(p.MaxVehicleSize),
		HourlyRate:                  p.Rate.HourlyRate,
		DailyRate:                   p.Rate.DailyRate,
		MinimumBookingDurationHours: p.Rate.MinimumBookingDurationHours,
		CreatedAt:                   p.CreatedAt.Format(time.RFC3339),
		UpdatedAt:                   p.UpdatedAt.Format(time.RFC3339),
	}

	if p.Location != nil {
		addr := p.Location.Address
		lat := p.Location.Latitude
		lng := p.Location.Longitude
		pr.Address = &addr
		pr.Latitude = &lat
		pr.Longitude = &lng
	}

	if p.Rules != nil {
		pr.EntryInstructions = p.Rules.EntryInstructions
		pr.NoOvernightParking = p.Rules.NoOvernightParking
		if p.Rules.OvernightRemovalTime != nil {
			t := p.Rules.OvernightRemovalTime.Format(time.RFC3339)
			pr.OvernightRemovalTime = &t
		}
		pr.RequiresCallBeforeArrival = p.Rules.RequiresCallBeforeArrival
		if p.Rules.CallBeforeArrivalMinutes != nil {
			v := int64(*p.Rules.CallBeforeArrivalMinutes)
			pr.CallBeforeArrivalMinutes = &v
		}
		pr.RequiresEntryCode = p.Rules.RequiresEntryCode
		pr.EntryCode = p.Rules.EntryCode
	}

	return pr
}

func ParkingsFromEntities(parkings []*aggregates.Parking) []ParkingResponse {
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
