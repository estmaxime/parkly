package response

import (
	"github.com/PureTeamLead/parkly/internal/application/dto"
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

type MapExploreMetaResponse struct {
	Zoom            int `json:"zoom"`
	TotalCandidates int `json:"total_candidates"`
}

type MapExploreItemResponse struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Lat          float64 `json:"lat"`
	Lng          float64 `json:"lng"`
	PriceFrom    float64 `json:"price_from"`
	PricingMode  string  `json:"pricing_mode"`
	RatingAvg    float64 `json:"rating_avg"`
	RatingCount  int     `json:"rating_count"`
	CoverPhotoID *string `json:"cover_photo_id,omitempty"`
}

type MapExploreResponse struct {
	Meta  MapExploreMetaResponse   `json:"meta"`
	Items []MapExploreItemResponse `json:"items"`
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

func MapExploreFromService(in *dto.MapExploreResponse) *MapExploreResponse {
	if in == nil {
		return nil
	}

	out := &MapExploreResponse{
		Meta: MapExploreMetaResponse{
			Zoom:            in.Meta.Zoom,
			TotalCandidates: in.Meta.TotalCandidates,
		},
		Items: make([]MapExploreItemResponse, 0, len(in.Items)),
	}

	for _, item := range in.Items {
		var coverPhotoID *string
		if item.CoverPhotoID != nil {
			value := item.CoverPhotoID.String()
			coverPhotoID = &value
		}

		out.Items = append(out.Items, MapExploreItemResponse{
			ID:           item.ID.String(),
			Title:        item.Title,
			Lat:          item.Lat,
			Lng:          item.Lng,
			PriceFrom:    item.PriceFrom,
			PricingMode:  item.PricingMode,
			RatingAvg:    item.RatingAvg,
			RatingCount:  item.RatingCount,
			CoverPhotoID: coverPhotoID,
		})
	}

	return out
}

func ParkingDetailsFromService(details *dto.ParkingDetails) *ParkingDetailsResponse {
	if details == nil || details.Parking == nil {
		return nil
	}

	photos := ParkingPhotosFromEntities(details.Photos)
	reviews := ReviewsFromEntities(details.Reviews)

	return &ParkingDetailsResponse{
		Parking:     ParkingFromEntity(details.Parking),
		Photos:      photos,
		Reviews:     reviews,
		RatingAvg:   details.RatingAvg,
		RatingCount: details.RatingCount,
	}
}
