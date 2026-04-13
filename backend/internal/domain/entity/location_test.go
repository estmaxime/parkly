package entity_test

import (
	"testing"

	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/domain/errs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewLocation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		address   string
		latitude  float64
		longitude float64
		wantErr   error
	}{
		{
			name:      "success",
			address:   "123 Main St, New York",
			latitude:  40.7128,
			longitude: -74.0060,
		},
		{
			name:      "boundary lat -90 accepted",
			address:   "South Pole",
			latitude:  -90.0,
			longitude: 0.0,
		},
		{
			name:      "boundary lat +90 accepted",
			address:   "North Pole",
			latitude:  90.0,
			longitude: 0.0,
		},
		{
			name:      "boundary lng -180 accepted",
			address:   "Date Line West",
			latitude:  0.0,
			longitude: -180.0,
		},
		{
			name:      "boundary lng +180 accepted",
			address:   "Date Line East",
			latitude:  0.0,
			longitude: 180.0,
		},
		{
			name:      "lat too low",
			address:   "Invalid",
			latitude:  -91.0,
			longitude: 0.0,
			wantErr:   errs.ErrInvalidLatitude,
		},
		{
			name:      "lat too high",
			address:   "Invalid",
			latitude:  91.0,
			longitude: 0.0,
			wantErr:   errs.ErrInvalidLatitude,
		},
		{
			name:      "lng too low",
			address:   "Invalid",
			latitude:  0.0,
			longitude: -181.0,
			wantErr:   errs.ErrInvalidLongitude,
		},
		{
			name:      "lng too high",
			address:   "Invalid",
			latitude:  0.0,
			longitude: 181.0,
			wantErr:   errs.ErrInvalidLongitude,
		},
		{
			name:      "empty address",
			address:   "",
			latitude:  0.0,
			longitude: 0.0,
			wantErr:   errs.ErrEmptyAddress,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			loc, err := entity.NewLocation(tt.address, tt.latitude, tt.longitude)
			if tt.wantErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.address, loc.Address)
			assert.Equal(t, tt.latitude, loc.Latitude)
			assert.Equal(t, tt.longitude, loc.Longitude)
		})
	}
}
