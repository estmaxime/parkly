package entity_test

import (
	"errors"
	"testing"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/errs"
)

func TestLocation_NewLocation(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name      string
		address   string
		latitude  float64
		longitude float64
		wantErr   error
	}{
		{name: "valid", address: "1 Main St", latitude: 37.7, longitude: -122.4},
		{name: "empty address", latitude: 37.7, longitude: -122.4, wantErr: errs.ErrEmptyAddress},
		{name: "invalid latitude low", address: "1 Main St", latitude: -91, longitude: -122.4, wantErr: errs.ErrInvalidLatitude},
		{name: "invalid latitude high", address: "1 Main St", latitude: 91, longitude: -122.4, wantErr: errs.ErrInvalidLatitude},
		{name: "invalid longitude low", address: "1 Main St", latitude: 37.7, longitude: -181, wantErr: errs.ErrInvalidLongitude},
		{name: "invalid longitude high", address: "1 Main St", latitude: 37.7, longitude: 181, wantErr: errs.ErrInvalidLongitude},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			location, err := entity.NewLocation(testCase.address, testCase.latitude, testCase.longitude)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}
			if testCase.wantErr == nil && location.Address != testCase.address {
				t.Fatalf("expected address %q, got %q", testCase.address, location.Address)
			}
		})
	}
}
