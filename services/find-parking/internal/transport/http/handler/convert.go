package handler

import (
	"github.com/estmaxime/parkly/services/find-parking/internal/domain/entity"
	"github.com/estmaxime/parkly/services/find-parking/internal/service/dto"
	"github.com/estmaxime/parkly/services/find-parking/internal/transport/http/oapi"
)

// The defaults api/openapi.yaml declares for searchParkings. The request
// validator writes them into the query before the generated binder reads it,
// so these only apply when a request reaches the handler without it.
const (
	defaultRadiusM = 1200
	defaultSortBy  = dto.SortByDistance
	defaultLimit   = 20
)

// searchQuery turns the bound query parameters into the service's query.
// The validator has already checked ranges, enums and lengths.
func searchQuery(params oapi.SearchParkingsParams) dto.SearchQuery {
	q := dto.SearchQuery{
		Latitude:       params.Latitude,
		Longitude:      params.Longitude,
		RadiusM:        intOr(params.RadiusM, defaultRadiusM),
		Text:           params.Q,
		SpotTypes:      nil,
		VehicleSizes:   nil,
		MinHourlyPrice: params.MinHourlyPrice,
		MaxHourlyPrice: params.MaxHourlyPrice,
		StartTime:      params.StartTime,
		EndTime:        params.EndTime,
		SortBy:         defaultSortBy,
		Desc:           params.Desc != nil && *params.Desc,
		Limit:          intOr(params.Limit, defaultLimit),
		Offset:         intOr(params.Offset, 0),
	}

	if params.SortBy != nil {
		q.SortBy = dto.SortField(*params.SortBy)
	}

	if params.SpotType != nil {
		for _, spotType := range *params.SpotType {
			q.SpotTypes = append(q.SpotTypes, entity.SpotType(spotType))
		}
	}

	if params.VehicleSize != nil {
		for _, size := range *params.VehicleSize {
			q.VehicleSizes = append(q.VehicleSizes, entity.VehicleSize(size))
		}
	}

	return q
}

// searchResults turns the service's results into the response body. Items is
// never nil, so an empty page is [] and not null.
func searchResults(items []dto.ParkingSummary) oapi.ParkingSearchResults {
	out := make([]oapi.ParkingSummary, 0, len(items))

	for i := range items {
		out = append(out, parkingSummary(&items[i]))
	}

	return oapi.ParkingSearchResults{Items: out}
}

func parkingSummary(item *dto.ParkingSummary) oapi.ParkingSummary {
	return oapi.ParkingSummary{
		Id:    item.ID,
		Title: item.Title,
		Location: oapi.Location{
			Address:   item.Location.Address,
			Latitude:  item.Location.Latitude,
			Longitude: item.Location.Longitude,
		},
		SpotType:       oapi.SpotType(item.SpotType),
		MaxVehicleSize: oapi.VehicleSize(item.MaxVehicleSize),
		Pricing: oapi.Pricing{
			HourlyRate:                  item.Rate.HourlyRate,
			DailyRate:                   item.Rate.DailyRate,
			MinimumBookingDurationHours: item.Rate.MinimumBookingDurationHours,
		},
		Rating: oapi.Rating{
			Average: item.RatingAverage,
			Count:   item.RatingCount,
		},
		ReviewTags: oapi.ReviewTags{
			EasyAccess:      item.Perks.EasyAccess,
			Safe:            item.Perks.Safe,
			AccurateListing: item.Perks.AccurateListing,
			GreatHost:       item.Perks.GreatHost,
			Clean:           item.Perks.Clean,
		},
		TotalBookings: item.TotalBookings,
		CoverPhotoId:  item.CoverPhotoID,
		DistanceM:     item.DistanceM,
	}
}

// intOr returns *p, or fallback when p is nil.
func intOr(p *int, fallback int) int {
	if p == nil {
		return fallback
	}

	return *p
}
