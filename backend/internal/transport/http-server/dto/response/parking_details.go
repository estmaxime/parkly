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
	Representation  string `json:"representation"`
	Zoom            int    `json:"zoom"`
	TotalCandidates int    `json:"total_candidates"`
}

type MapExploreItemResponse struct {
	Type         string   `json:"type"`
	ID           *string  `json:"id,omitempty"`
	Title        *string  `json:"title,omitempty"`
	Lat          float64  `json:"lat"`
	Lng          float64  `json:"lng"`
	PriceFrom    *float64 `json:"price_from,omitempty"`
	PricingMode  *string  `json:"pricing_mode,omitempty"`
	RatingAvg    *float64 `json:"rating_avg,omitempty"`
	RatingCount  *int     `json:"rating_count,omitempty"`
	CoverPhotoID *string  `json:"cover_photo_id,omitempty"`
	ClusterID    *string  `json:"cluster_id,omitempty"`
	Count        *int     `json:"count,omitempty"`
	PriceFromMin *float64 `json:"price_from_min,omitempty"`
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
			Representation:  string(in.Meta.Representation),
			Zoom:            in.Meta.Zoom,
			TotalCandidates: in.Meta.TotalCandidates,
		},
		Items: make([]MapExploreItemResponse, 0, len(in.Items)),
	}

	for _, item := range in.Items {
		var id *string
		if item.ID != nil {
			value := item.ID.String()
			id = &value
		}
		var coverPhotoID *string
		if item.CoverPhotoID != nil {
			value := item.CoverPhotoID.String()
			coverPhotoID = &value
		}

		out.Items = append(out.Items, MapExploreItemResponse{
			Type:         item.Type,
			ID:           id,
			Title:        item.Title,
			Lat:          item.Lat,
			Lng:          item.Lng,
			PriceFrom:    item.PriceFrom,
			PricingMode:  item.PricingMode,
			RatingAvg:    item.RatingAvg,
			RatingCount:  item.RatingCount,
			CoverPhotoID: coverPhotoID,
			ClusterID:    item.ClusterID,
			Count:        item.Count,
			PriceFromMin: item.PriceFromMin,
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
