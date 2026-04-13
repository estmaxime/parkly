package aggregate_test

import (
	"testing"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/domain/errs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mustRate(t *testing.T, hourly *float64) *entity.ParkingRate {
	t.Helper()
	rate, err := entity.NewParkingRates(1, hourly, nil)
	require.NoError(t, err)
	return rate
}

func mustLocation(t *testing.T) *entity.Location {
	t.Helper()
	loc, err := entity.NewLocation("123 Test St", 40.0, -74.0)
	require.NoError(t, err)
	return &loc
}

func h(v float64) *float64 { return &v }

func validParking(t *testing.T) *aggregate.Parking {
	t.Helper()
	p, err := aggregate.NewParking(
		entity.NewUserID(),
		"Test Parking",
		nil,
		entity.SpotTypeDriveway,
		entity.VehicleSizeCompact,
		mustLocation(t),
		nil,
		mustRate(t, h(5.0)),
	)
	require.NoError(t, err)
	return p
}

func TestNewParking(t *testing.T) {
	t.Parallel()

	ownerID := entity.NewUserID()
	loc := mustLocation(t)
	rate := mustRate(t, h(5.0))

	tests := []struct {
		name           string
		title          string
		spotType       entity.SpotType
		maxVehicleSize entity.VehicleSize
		wantErr        error
	}{
		{
			name:           "success",
			title:          "My Parking",
			spotType:       entity.SpotTypeDriveway,
			maxVehicleSize: entity.VehicleSizeCompact,
		},
		{
			name:           "empty title",
			title:          "",
			spotType:       entity.SpotTypeDriveway,
			maxVehicleSize: entity.VehicleSizeCompact,
			wantErr:        errs.ErrInvalidParkingTitle,
		},
		{
			name:           "empty spot type",
			title:          "My Parking",
			spotType:       "",
			maxVehicleSize: entity.VehicleSizeCompact,
			wantErr:        errs.ErrInvalidParkingSpotType,
		},
		{
			name:           "empty max vehicle size",
			title:          "My Parking",
			spotType:       entity.SpotTypeDriveway,
			maxVehicleSize: "",
			wantErr:        errs.ErrInvalidParkingMaxVehicleSize,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p, err := aggregate.NewParking(
				ownerID,
				tt.title,
				nil,
				tt.spotType,
				tt.maxVehicleSize,
				loc,
				nil,
				rate,
			)
			if tt.wantErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, p)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, p)
			assert.Equal(t, ownerID, p.OwnerID)
			assert.Equal(t, tt.title, p.Title)
			assert.Equal(t, tt.spotType, p.SpotType)
			assert.Equal(t, tt.maxVehicleSize, p.MaxVehicleSize)
			assert.NotEmpty(t, p.ID)
		})
	}
}

func TestParking_UpdateTitle(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		p := validParking(t)
		require.NoError(t, p.UpdateTitle("New Title"))
		assert.Equal(t, "New Title", p.Title)
	})

	t.Run("empty title returns error", func(t *testing.T) {
		t.Parallel()
		p := validParking(t)
		err := p.UpdateTitle("")
		assert.ErrorIs(t, err, errs.ErrInvalidParkingTitle)
	})
}

func TestParking_UpdateSpotType(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		p := validParking(t)
		require.NoError(t, p.UpdateSpotType(entity.SpotTypeGarage))
		assert.Equal(t, entity.SpotTypeGarage, p.SpotType)
	})

	t.Run("empty spot type returns error", func(t *testing.T) {
		t.Parallel()
		p := validParking(t)
		err := p.UpdateSpotType("")
		assert.ErrorIs(t, err, errs.ErrInvalidParkingSpotType)
	})
}

func TestParking_UpdateMaxVehicleSize(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		p := validParking(t)
		require.NoError(t, p.UpdateMaxVehicleSize(entity.VehicleSizeSUV))
		assert.Equal(t, entity.VehicleSizeSUV, p.MaxVehicleSize)
	})

	t.Run("empty size returns error", func(t *testing.T) {
		t.Parallel()
		p := validParking(t)
		err := p.UpdateMaxVehicleSize("")
		assert.ErrorIs(t, err, errs.ErrInvalidParkingMaxVehicleSize)
	})
}

func TestParking_UpdateDescription(t *testing.T) {
	t.Parallel()
	p := validParking(t)
	p.UpdateDescription("Great spot near downtown")
	require.NotNil(t, p.Description)
	assert.Equal(t, "Great spot near downtown", *p.Description)
}

func TestParking_UpdateLocation(t *testing.T) {
	t.Parallel()
	p := validParking(t)
	newLoc, err := entity.NewLocation("456 Oak Ave", 51.5, -0.12)
	require.NoError(t, err)
	p.UpdateLocation(&newLoc)
	assert.Equal(t, "456 Oak Ave", p.Location.Address)
}

func TestParking_UpdateRate(t *testing.T) {
	t.Parallel()
	p := validParking(t)
	newRate := mustRate(t, h(20.0))
	p.UpdateRate(newRate)
	assert.Equal(t, h(20.0), p.Rate.HourlyRate)
}
