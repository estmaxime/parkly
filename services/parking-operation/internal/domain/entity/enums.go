package entity

import "github.com/estmaxime/parkly/services/parking-operation/internal/domain/errs"

// SpotType is the kind of place a listing is.
type SpotType string

const (
	// SpotTypeDriveway is a private driveway.
	SpotTypeDriveway SpotType = "driveway"
	// SpotTypeGarage is a garage.
	SpotTypeGarage SpotType = "garage"
	// SpotTypeStreet is a street spot.
	SpotTypeStreet SpotType = "street"
	// SpotTypeElectricVehicle is a spot with a charger.
	SpotTypeElectricVehicle SpotType = "electric_vehicle"
)

// VehicleSize is the largest vehicle a listing fits.
type VehicleSize string

const (
	// VehicleSizeCompact fits compact cars.
	VehicleSizeCompact VehicleSize = "compact"
	// VehicleSizeSUV fits SUVs.
	VehicleSizeSUV VehicleSize = "suv"
	// VehicleSizeVan fits vans.
	VehicleSizeVan VehicleSize = "van"
)

// NewSpotTypeFromString parses a spot type.
func NewSpotTypeFromString(s string) (SpotType, error) {
	switch s {
	case string(SpotTypeDriveway):
		return SpotTypeDriveway, nil
	case string(SpotTypeGarage):
		return SpotTypeGarage, nil
	case string(SpotTypeStreet):
		return SpotTypeStreet, nil
	case string(SpotTypeElectricVehicle):
		return SpotTypeElectricVehicle, nil
	default:
		return "", errs.ErrInvalidParkingSpotType
	}
}

// NewVehicleSizeFromString parses a vehicle size.
func NewVehicleSizeFromString(s string) (VehicleSize, error) {
	switch s {
	case string(VehicleSizeCompact):
		return VehicleSizeCompact, nil
	case string(VehicleSizeSUV):
		return VehicleSizeSUV, nil
	case string(VehicleSizeVan):
		return VehicleSizeVan, nil
	default:
		return "", errs.ErrInvalidParkingMaxVehicleSize
	}
}

// String returns the spot type as stored.
func (s SpotType) String() string {
	return string(s)
}

// String returns the vehicle size as stored.
func (v VehicleSize) String() string {
	return string(v)
}
