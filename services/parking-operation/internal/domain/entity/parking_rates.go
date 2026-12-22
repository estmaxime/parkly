package entity

import (
	"fmt"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/errs"
)

// ParkingRate is a listing's pricing: an hourly and/or a daily rate and a minimum booking length.
type ParkingRate struct {
	HourlyRate                  *float64
	DailyRate                   *float64
	MinimumBookingDurationHours int
}

// NewParkingRates returns validated pricing.
func NewParkingRates(minimumBookingDurationHours int, hourlyRate, dailyRate *float64) (*ParkingRate, error) {
	const op = "entities.NewParkingRates"

	rates := &ParkingRate{
		MinimumBookingDurationHours: minimumBookingDurationHours,
		HourlyRate:                  hourlyRate,
		DailyRate:                   dailyRate,
	}

	if err := rates.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return rates, nil
}

// UpdateHourlyRate sets the hourly rate.
func (r *ParkingRate) UpdateHourlyRate(hourlyRate float64) error {
	r.HourlyRate = &hourlyRate

	return r.validate()
}

// UpdateDailyRate sets the daily rate.
func (r *ParkingRate) UpdateDailyRate(dailyRate float64) error {
	r.DailyRate = &dailyRate

	return r.validate()
}

// UpdateMinimumBookingDurationHours sets the minimum booking length.
func (r *ParkingRate) UpdateMinimumBookingDurationHours(hours int) error {
	r.MinimumBookingDurationHours = hours

	return r.validate()
}

func (r *ParkingRate) validate() error {
	if r.HourlyRate == nil && r.DailyRate == nil {
		return errs.ErrInvalidParkingPricing
	}

	if r.HourlyRate != nil && *r.HourlyRate <= 0 {
		return errs.ErrInvalidParkingPricing
	}

	if r.DailyRate != nil && *r.DailyRate <= 0 {
		return errs.ErrInvalidParkingPricing
	}

	if r.MinimumBookingDurationHours < 1 {
		return errs.ErrInvalidMinimumBookingDurationHours
	}

	return nil
}
