package entities

import (
	"fmt"
	"github.com/PureTeamLead/parkly/internal/domain/errs"
)

type ParkingRateOpt func(*ParkingRate)

func WithHourlyRate(hourlyRate float64) ParkingRateOpt {
	return func(r *ParkingRate) {
		r.HourlyRate = &hourlyRate
	}
}

func WithDailyRate(dailyRate float64) ParkingRateOpt {
	return func(r *ParkingRate) {
		r.DailyRate = &dailyRate
	}
}

type ParkingRate struct {
	HourlyRate                  *float64
	DailyRate                   *float64
	MinimumBookingDurationHours int
}

func NewParkingRates(minimumBookingDurationHours int, opts ...ParkingRateOpt) (*ParkingRate, error) {
	const op = "entities.NewParkingRates"
	rates := &ParkingRate{
		MinimumBookingDurationHours: minimumBookingDurationHours,
	}

	for _, opt := range opts {
		opt(rates)
	}

	if err := rates.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return rates, nil
}

func (r *ParkingRate) UpdateHourlyRate(hourlyRate float64) error {
	r.HourlyRate = &hourlyRate
	return r.validate()
}

func (r *ParkingRate) UpdateDailyRate(dailyRate float64) error {
	r.DailyRate = &dailyRate
	return r.validate()
}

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
