package entity_test

import (
	"errors"
	"testing"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/errs"
)

func TestParkingRate_NewParkingRatesValidation(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name     string
		hourly   *float64
		daily    *float64
		minHours int
		wantErr  error
	}{
		{name: "hourly only", hourly: float64Ptr(5), minHours: 1},
		{name: "daily only", daily: float64Ptr(30), minHours: 1},
		{name: "missing prices", minHours: 1, wantErr: errs.ErrInvalidParkingPricing},
		{name: "negative hourly", hourly: float64Ptr(-1), minHours: 1, wantErr: errs.ErrInvalidParkingPricing},
		{name: "negative daily", daily: float64Ptr(-1), minHours: 1, wantErr: errs.ErrInvalidParkingPricing},
		{name: "zero minimum", hourly: float64Ptr(5), minHours: 0, wantErr: errs.ErrInvalidMinimumBookingDurationHours},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			rate, err := entity.NewParkingRates(testCase.minHours, testCase.hourly, testCase.daily)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}
			if testCase.wantErr == nil && rate.MinimumBookingDurationHours != testCase.minHours {
				t.Fatalf("expected min hours %d, got %d", testCase.minHours, rate.MinimumBookingDurationHours)
			}
		})
	}
}

func TestParkingRate_UpdateMethods(t *testing.T) {
	t.Parallel()
	rate, err := entity.NewParkingRates(1, float64Ptr(5), nil)
	if err != nil {
		t.Fatalf("NewParkingRates returned error: %v", err)
	}

	if err = rate.UpdateHourlyRate(7); err != nil {
		t.Fatalf("UpdateHourlyRate returned error: %v", err)
	}
	if rate.HourlyRate == nil || *rate.HourlyRate != 7 {
		t.Fatalf("expected hourly rate 7")
	}
	if err = rate.UpdateDailyRate(40); err != nil {
		t.Fatalf("UpdateDailyRate returned error: %v", err)
	}
	if rate.DailyRate == nil || *rate.DailyRate != 40 {
		t.Fatalf("expected daily rate 40")
	}
	if err = rate.UpdateMinimumBookingDurationHours(2); err != nil {
		t.Fatalf("UpdateMinimumBookingDurationHours returned error: %v", err)
	}
	if err = rate.UpdateHourlyRate(0); !errors.Is(err, errs.ErrInvalidParkingPricing) {
		t.Fatalf("expected invalid pricing error, got %v", err)
	}
}

func float64Ptr(value float64) *float64 {
	return &value
}
