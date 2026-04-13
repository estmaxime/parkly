package entity_test

import (
	"testing"

	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/domain/errs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewUserRoleFromString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input   string
		want    entity.UserRole
		wantErr error
	}{
		{"admin", entity.AdminRole, nil},
		{"normal_user", entity.UserRoleRegular, nil},
		{"parking_owner", entity.OwnerRole, nil},
		{"unknown", "", errs.ErrInvalidUserRole},
		{"", "", errs.ErrInvalidUserRole},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()
			role, err := entity.NewUserRoleFromString(tt.input)
			if tt.wantErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, role)
		})
	}
}

func TestNewSpotTypeFromString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input   string
		want    entity.SpotType
		wantErr error
	}{
		{"driveway", entity.SpotTypeDriveway, nil},
		{"garage", entity.SpotTypeGarage, nil},
		{"street", entity.SpotTypeStreet, nil},
		{"rooftop", "", errs.ErrInvalidParkingSpotType},
		{"", "", errs.ErrInvalidParkingSpotType},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()
			st, err := entity.NewSpotTypeFromString(tt.input)
			if tt.wantErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, st)
		})
	}
}

func TestNewVehicleSizeFromString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input   string
		want    entity.VehicleSize
		wantErr error
	}{
		{"compact", entity.VehicleSizeCompact, nil},
		{"suv", entity.VehicleSizeSUV, nil},
		{"van", entity.VehicleSizeVan, nil},
		{"truck", "", errs.ErrInvalidParkingMaxVehicleSize},
		{"", "", errs.ErrInvalidParkingMaxVehicleSize},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()
			vs, err := entity.NewVehicleSizeFromString(tt.input)
			if tt.wantErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, vs)
		})
	}
}

func TestNewBookingStatusFromString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input   string
		want    entity.BookingStatus
		wantErr error
	}{
		{"pending", entity.BookingStatusPending, nil},
		{"active", entity.BookingStatusActive, nil},
		{"completed", entity.BookingStatusCompleted, nil},
		{"cancelled", entity.BookingStatusCancelled, nil},
		{"unknown", "", errs.ErrInvalidBookingStatus},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()
			bs, err := entity.NewBookingStatusFromString(tt.input)
			if tt.wantErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, bs)
		})
	}
}

func TestBookingStatus_CanTransitionTo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		from entity.BookingStatus
		to   entity.BookingStatus
		want bool
	}{
		{entity.BookingStatusPending, entity.BookingStatusActive, true},
		{entity.BookingStatusPending, entity.BookingStatusCancelled, true},
		{entity.BookingStatusPending, entity.BookingStatusCompleted, false},
		{entity.BookingStatusActive, entity.BookingStatusCompleted, true},
		{entity.BookingStatusActive, entity.BookingStatusCancelled, true},
		{entity.BookingStatusActive, entity.BookingStatusPending, false},
		{entity.BookingStatusCompleted, entity.BookingStatusCancelled, false},
		{entity.BookingStatusCompleted, entity.BookingStatusActive, false},
		{entity.BookingStatusCancelled, entity.BookingStatusActive, false},
		{entity.BookingStatusCancelled, entity.BookingStatusPending, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.from)+"->"+string(tt.to), func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tt.from.CanTransitionTo(tt.to))
		})
	}
}
