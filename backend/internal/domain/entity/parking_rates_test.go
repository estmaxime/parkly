package entity_test

import (
	"testing"

	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/domain/errs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ptr64(v float64) *float64 { return &v }

func TestNewParkingRates(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		minDuration int
		hourly      *float64
		daily       *float64
		wantErr     error
	}{
		{
			name:        "hourly rate only",
			minDuration: 1,
			hourly:      ptr64(5.0),
			daily:       nil,
		},
		{
			name:        "daily rate only",
			minDuration: 1,
			hourly:      nil,
			daily:       ptr64(50.0),
		},
		{
			name:        "both rates set",
			minDuration: 2,
			hourly:      ptr64(10.0),
			daily:       ptr64(80.0),
		},
		{
			name:        "no rates set",
			minDuration: 1,
			hourly:      nil,
			daily:       nil,
			wantErr:     errs.ErrInvalidParkingPricing,
		},
		{
			name:        "hourly rate zero",
			minDuration: 1,
			hourly:      ptr64(0),
			daily:       nil,
			wantErr:     errs.ErrInvalidParkingPricing,
		},
		{
			name:        "hourly rate negative",
			minDuration: 1,
			hourly:      ptr64(-5.0),
			daily:       nil,
			wantErr:     errs.ErrInvalidParkingPricing,
		},
		{
			name:        "daily rate zero",
			minDuration: 1,
			hourly:      nil,
			daily:       ptr64(0),
			wantErr:     errs.ErrInvalidParkingPricing,
		},
		{
			name:        "minimum duration zero",
			minDuration: 0,
			hourly:      ptr64(5.0),
			daily:       nil,
			wantErr:     errs.ErrInvalidMinimumBookingDurationHours,
		},
		{
			name:        "minimum duration negative",
			minDuration: -1,
			hourly:      ptr64(5.0),
			daily:       nil,
			wantErr:     errs.ErrInvalidMinimumBookingDurationHours,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rate, err := entity.NewParkingRates(tt.minDuration, tt.hourly, tt.daily)
			if tt.wantErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, rate)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, rate)
			assert.Equal(t, tt.minDuration, rate.MinimumBookingDurationHours)
		})
	}
}

func TestParkingRate_UpdateHourlyRate(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		rate, _ := entity.NewParkingRates(1, ptr64(5.0), nil)
		require.NoError(t, rate.UpdateHourlyRate(10.0))
		assert.Equal(t, ptr64(10.0), rate.HourlyRate)
	})

	t.Run("zero rate rejected", func(t *testing.T) {
		t.Parallel()
		rate, _ := entity.NewParkingRates(1, ptr64(5.0), nil)
		err := rate.UpdateHourlyRate(0)
		assert.ErrorIs(t, err, errs.ErrInvalidParkingPricing)
	})
}

func TestParkingRate_UpdateDailyRate(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		rate, _ := entity.NewParkingRates(1, nil, ptr64(50.0))
		require.NoError(t, rate.UpdateDailyRate(100.0))
		assert.Equal(t, ptr64(100.0), rate.DailyRate)
	})

	t.Run("negative rate rejected", func(t *testing.T) {
		t.Parallel()
		rate, _ := entity.NewParkingRates(1, nil, ptr64(50.0))
		err := rate.UpdateDailyRate(-1.0)
		assert.ErrorIs(t, err, errs.ErrInvalidParkingPricing)
	})
}

func TestParkingRate_UpdateMinimumBookingDurationHours(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		rate, _ := entity.NewParkingRates(1, ptr64(5.0), nil)
		require.NoError(t, rate.UpdateMinimumBookingDurationHours(3))
		assert.Equal(t, 3, rate.MinimumBookingDurationHours)
	})

	t.Run("zero duration rejected", func(t *testing.T) {
		t.Parallel()
		rate, _ := entity.NewParkingRates(1, ptr64(5.0), nil)
		err := rate.UpdateMinimumBookingDurationHours(0)
		assert.ErrorIs(t, err, errs.ErrInvalidMinimumBookingDurationHours)
	})
}
