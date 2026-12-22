package aggregate_test

import (
	"errors"
	"testing"
	"time"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/errs"
)

func TestParking_NewParkingValidation(t *testing.T) {
	t.Parallel()

	location := &entity.Location{Address: "1 Main St", Latitude: 37.7, Longitude: -122.4}
	rate := &entity.ParkingRate{HourlyRate: float64Ptr(8), MinimumBookingDurationHours: 1}
	rules := &entity.AccessRules{}
	testCases := []struct {
		name     string
		title    string
		spotType entity.SpotType
		size     entity.VehicleSize
		wantErr  error
	}{
		{name: "valid", title: "Garage", spotType: entity.SpotTypeGarage, size: entity.VehicleSizeSUV},
		{name: "missing title", spotType: entity.SpotTypeGarage, size: entity.VehicleSizeSUV, wantErr: errs.ErrInvalidParkingTitle},
		{name: "missing spot type", title: "Garage", size: entity.VehicleSizeSUV, wantErr: errs.ErrInvalidParkingSpotType},
		{name: "missing vehicle size", title: "Garage", spotType: entity.SpotTypeGarage, wantErr: errs.ErrInvalidParkingMaxVehicleSize},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			parking, err := aggregate.NewParking(entity.NewUserID(), testCase.title, nil, testCase.spotType, testCase.size, location, rules, rate)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}

			if testCase.wantErr == nil && parking.ID.UUID() == parking.OwnerID.UUID() {
				t.Fatalf("expected distinct parking and owner ids")
			}
		})
	}
}

func TestParking_UpdateMethods(t *testing.T) {
	t.Parallel()

	location := &entity.Location{Address: "1 Main St", Latitude: 37.7, Longitude: -122.4}
	rate := &entity.ParkingRate{HourlyRate: float64Ptr(8), MinimumBookingDurationHours: 1}

	parking, err := aggregate.NewParking(
		entity.NewUserID(),
		"Garage",
		nil,
		entity.SpotTypeGarage,
		entity.VehicleSizeSUV,
		location,
		&entity.AccessRules{},
		rate,
	)
	if err != nil {
		t.Fatalf("NewParking returned error: %v", err)
	}

	createdUpdatedAt := parking.UpdatedAt

	if err = parking.UpdateTitle("Driveway"); err != nil {
		t.Fatalf("UpdateTitle returned error: %v", err)
	}

	if parking.Title != "Driveway" || parking.UpdatedAt.Before(createdUpdatedAt) {
		t.Fatalf("expected title and timestamp update")
	}

	if err = parking.UpdateTitle(""); !errors.Is(err, errs.ErrInvalidParkingTitle) {
		t.Fatalf("expected invalid title error, got %v", err)
	}

	parking.Title = "Driveway"

	parking.UpdateDescription("covered")

	if parking.Description == nil || *parking.Description != "covered" {
		t.Fatalf("expected description update")
	}

	newLocation := &entity.Location{Address: "2 Main St", Latitude: 40, Longitude: -70}
	parking.UpdateLocation(newLocation)

	if parking.Location != newLocation {
		t.Fatalf("expected location update")
	}

	if err = parking.UpdateSpotType(entity.SpotTypeStreet); err != nil {
		t.Fatalf("UpdateSpotType returned error: %v", err)
	}

	if err = parking.UpdateSpotType(""); !errors.Is(err, errs.ErrInvalidParkingSpotType) {
		t.Fatalf("expected invalid spot type error, got %v", err)
	}

	parking.SpotType = entity.SpotTypeStreet

	if err = parking.UpdateMaxVehicleSize(entity.VehicleSizeVan); err != nil {
		t.Fatalf("UpdateMaxVehicleSize returned error: %v", err)
	}

	if err = parking.UpdateMaxVehicleSize(""); !errors.Is(err, errs.ErrInvalidParkingMaxVehicleSize) {
		t.Fatalf("expected invalid size error, got %v", err)
	}

	newRate := &entity.ParkingRate{DailyRate: float64Ptr(30), MinimumBookingDurationHours: 2}
	parking.UpdateRate(newRate)

	if parking.Rate.DailyRate == nil || *parking.Rate.DailyRate != 30 {
		t.Fatalf("expected rate update")
	}

	removalTime := time.Now()
	rules := &entity.AccessRules{NoOvernightParking: true, OvernightRemovalTime: &removalTime}
	parking.UpdateAccessRules(rules)

	if parking.Rules != rules {
		t.Fatalf("expected rules update")
	}
}

func float64Ptr(value float64) *float64 {
	return &value
}
