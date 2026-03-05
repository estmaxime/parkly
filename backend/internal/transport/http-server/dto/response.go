package dto

import (
	"database/sql"
	"time"

	"parkly-backend/internal/domain/entities"
	svc "parkly-backend/internal/services"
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

type ParkingResponse struct {
	ID                          string   `json:"id"`
	OwnerID                     string   `json:"owner_id"`
	Title                       string   `json:"title"`
	Description                 *string  `json:"description,omitempty"`
	Address                     *string  `json:"address,omitempty"`
	Latitude                    *float64 `json:"latitude,omitempty"`
	Longitude                   *float64 `json:"longitude,omitempty"`
	SpotType                    string   `json:"spot_type"`
	MaxVehicleSize              string   `json:"max_vehicle_size"`
	HourlyRate                  *float64 `json:"hourly_rate,omitempty"`
	DailyRate                   *float64 `json:"daily_rate,omitempty"`
	MinimumBookingDurationHours int      `json:"minimum_booking_duration_hours"`
	Rating                      *float64 `json:"rating,omitempty"`
	TotalBookings               int      `json:"total_bookings"`
	EntryInstructions           *string  `json:"entry_instructions,omitempty"`
	NoOvernightParking          bool     `json:"no_overnight_parking"`
	OvernightRemovalTime        *string  `json:"overnight_removal_time,omitempty"`
	RequiresCallBeforeArrival   bool     `json:"requires_call_before_arrival"`
	CallBeforeArrivalMinutes    *int64   `json:"call_before_arrival_minutes,omitempty"`
	RequiresEntryCode           bool     `json:"requires_entry_code"`
	EntryCode                   *string  `json:"entry_code,omitempty"`
	CreatedAt                   string   `json:"created_at"`
	UpdatedAt                   string   `json:"updated_at"`
}

type ParkingPhotoResponse struct {
	ID        string `json:"id"`
	ParkingID string `json:"parking_id"`
	Image     []byte `json:"image"`
	IsCover   bool   `json:"is_cover"`
	SortOrder int    `json:"sort_order"`
}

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

type ParkingDetailsResponse struct {
	Parking     ParkingResponse        `json:"parking"`
	Photos      []ParkingPhotoResponse `json:"photos"`
	Reviews     []ReviewResponse       `json:"reviews"`
	RatingAvg   float64                `json:"rating_avg"`
	RatingCount int                    `json:"rating_count"`
}

func ExploreItemsFromService(items []svc.ExploreItem) []ExploreParkingItemResponse {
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
		Description:                 nullableString(p.Description),
		Address:                     nullableString(p.Address),
		Latitude:                    nullableFloat64(p.Latitude),
		Longitude:                   nullableFloat64(p.Longitude),
		SpotType:                    string(p.SpotType),
		MaxVehicleSize:              string(p.MaxVehicleSize),
		HourlyRate:                  nullableFloat64(p.HourlyRate),
		DailyRate:                   nullableFloat64(p.DailyRate),
		MinimumBookingDurationHours: p.MinimumBookingDurationHours,
		Rating:                      nullableFloat64(p.Rating),
		TotalBookings:               p.TotalBookings,
		EntryInstructions:           nullableString(p.EntryInstructions),
		NoOvernightParking:          p.NoOvernightParking,
		OvernightRemovalTime:        nullableString(p.OvernightRemovalTime),
		RequiresCallBeforeArrival:   p.RequiresCallBeforeArrival,
		CallBeforeArrivalMinutes:    nullableInt64(p.CallBeforeArrivalMinutes),
		RequiresEntryCode:           p.RequiresEntryCode,
		EntryCode:                   nullableString(p.EntryCode),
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

func ParkingDetailsFromService(details *svc.ParkingDetails) *ParkingDetailsResponse {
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
			ReviewText:      nullableString(review.ReviewText),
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

func nullableString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	v := value.String
	return &v
}

func nullableFloat64(value sql.NullFloat64) *float64 {
	if !value.Valid {
		return nil
	}
	v := value.Float64
	return &v
}

func nullableInt64(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	v := value.Int64
	return &v
}
