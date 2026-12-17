package entity

import "github.com/estmaxime/parkly/services/parking-operation/internal/domain/errs"

type SpotType string

const (
	SpotTypeDriveway        SpotType = "driveway"
	SpotTypeGarage          SpotType = "garage"
	SpotTypeStreet          SpotType = "street"
	SpotTypeElectricVehicle SpotType = "electric_vehicle"
)

type VehicleSize string

const (
	VehicleSizeCompact VehicleSize = "compact"
	VehicleSizeSUV     VehicleSize = "suv"
	VehicleSizeVan     VehicleSize = "van"
)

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

func (s SpotType) String() string {
	return string(s)
}

func (v VehicleSize) String() string {
	return string(v)
}
