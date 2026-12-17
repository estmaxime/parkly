package dto

import (
	"database/sql"

	appdto "github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/domain/entity"
)

type ExploreParking struct {
	ID                  string
	Title               string
	Address             string
	Lat                 float64
	Lng                 float64
	CoverPhotoID        sql.NullString
	EasyAccess          sql.NullBool
	Safe                sql.NullBool
	AccurateListing     sql.NullBool
	GreatHost           sql.NullBool
	Clean               sql.NullBool
	DailyRate           sql.NullFloat64
	HourlyRate          sql.NullFloat64
	MinimumBookingHours int
	VehicleType         string
	SpotType            string
	DistanceM           float64
	AvgRating           float64
	RatingsCount        int
	TotalBookings       int
}

type ParkingStats struct {
	ParkingID     string
	RatingAvg     float64
	RatingCount   int
	TotalBookings int
}

type ParkingPerks struct {
	ParkingID string
}

func (ep *ExploreParking) ToApplication() (*appdto.ExploreParking, error) {
	priceRate, err := entity.NewParkingRates(
		ep.MinimumBookingHours,
		nullFloat64ToPtr(ep.HourlyRate),
		nullFloat64ToPtr(ep.DailyRate),
	)

	if err != nil {
		return nil, err
	}

	stats := &appdto.ParkingStats{
		RatingAvg:     ep.AvgRating,
		RatingCount:   ep.RatingsCount,
		TotalBookings: ep.TotalBookings,
	}

	perks := &entity.ParkingPerks{
		EasyAccess:      ep.EasyAccess.Bool,
		Safe:            ep.Safe.Bool,
		AccurateListing: ep.AccurateListing.Bool,
		GreatHost:       ep.GreatHost.Bool,
		Clean:           ep.Clean.Bool,
	}

	return &appdto.ExploreParking{
		ID:           ep.ID,
		Title:        ep.Title,
		Address:      ep.Address,
		Lat:          ep.Lat,
		Lng:          ep.Lng,
		CoverPhotoID: nullStringToPtr(ep.CoverPhotoID),
		Price:        priceRate,
		DistanceToKM: ep.DistanceM / 1000.0,
		Stats:        stats,
		Perks:        perks,
	}, nil
}
