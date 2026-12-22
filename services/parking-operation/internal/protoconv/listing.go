// Package protoconv turns domain values into the messages of services/protos that both
// the gRPC server and the events use.
package protoconv

import (
	"math"

	parkingoperationv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/parking_operation/v1"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
)

const centsPerUnit = 100

// Location returns nil for a listing without coordinates.
func Location(location *entity.Location) *parkingoperationv1.Location {
	if location == nil {
		return nil
	}

	return &parkingoperationv1.Location{
		Address:   location.Address,
		Latitude:  location.Latitude,
		Longitude: location.Longitude,
	}
}

// Rate returns a listing's pricing, its decimal rates in whole cents.
func Rate(rate entity.ParkingRate) *parkingoperationv1.ParkingRate {
	return &parkingoperationv1.ParkingRate{
		HourlyRateCents:             cents(rate.HourlyRate),
		DailyRateCents:              cents(rate.DailyRate),
		MinimumBookingDurationHours: int32(rate.MinimumBookingDurationHours), //nolint:gosec // an integer column, so it fits
	}
}

// cents returns a decimal amount in whole cents, or nil for none.
func cents(amount *float64) *int64 {
	if amount == nil {
		return nil
	}

	c := int64(math.Round(*amount * centsPerUnit))

	return &c
}
