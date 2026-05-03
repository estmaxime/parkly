package dto

import (
	"fmt"

	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
)

type ExploreParking struct {
	ID           string
	Title        string
	Address      string
	Lat          float64
	Lng          float64
	CoverPhotoID *string
	Price        *entity.ParkingRate
	Perks        *entity.ParkingPerks
	Stats        *ParkingStats
	DistanceToKM float64
}

func NewExploreParking(id, title, address string, lat, lng float64, price *entity.ParkingRate, perks *entity.ParkingPerks, stats *ParkingStats) (*ExploreParking, error) {
	if price == nil {
		return nil, errs.ErrInternal("empty price is not allowed", fmt.Errorf("price must be provided for explore parking"))
	}

	if stats == nil {
		return nil, errs.ErrInternal("empty stats is not allowed", fmt.Errorf("stats must be provided for explore parking"))
	}

	if perks == nil {
		return nil, errs.ErrInternal("empty perks is not allowed", fmt.Errorf("perks must be provided for explore parking"))
	}

	return &ExploreParking{
		ID:      id,
		Title:   title,
		Address: address,
		Lat:     lat,
		Perks:   perks,
		Lng:     lng,
		Price:   price,
		Stats:   stats,
	}, nil
}
