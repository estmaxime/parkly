package entity

// SpotType is the kind of spot a listing offers. The values match the
// spot_type enum of explore_parkings and parking-operation's.
type SpotType string

// The spot types.
const (
	SpotTypeDriveway        SpotType = "driveway"
	SpotTypeGarage          SpotType = "garage"
	SpotTypeStreet          SpotType = "street"
	SpotTypeElectricVehicle SpotType = "electric_vehicle"
)

// VehicleSize is the largest vehicle a listing takes. The values match the
// vehicle_size enum of explore_parkings and parking-operation's.
type VehicleSize string

// The vehicle sizes.
const (
	VehicleSizeCompact VehicleSize = "compact"
	VehicleSizeSUV     VehicleSize = "suv"
	VehicleSizeVan     VehicleSize = "van"
)
