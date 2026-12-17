package entity

import "github.com/estmaxime/parkly/services/parking-operation/internal/domain/errs"

type Location struct {
	Address   string
	Latitude  float64
	Longitude float64
}

func NewLocation(address string, latitude, longitude float64) (Location, error) {
	if latitude < -90 || latitude > 90 {
		return Location{}, errs.ErrInvalidLatitude
	}
	if longitude < -180 || longitude > 180 {
		return Location{}, errs.ErrInvalidLongitude
	}
	if address == "" {
		return Location{}, errs.ErrEmptyAddress
	}

	return Location{
		Address:   address,
		Latitude:  latitude,
		Longitude: longitude,
	}, nil
}
