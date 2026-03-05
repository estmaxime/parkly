package entities

// SpotType represents the type of parking spot.
type SpotType string

// SpotType values describe the available parking spot types.
const (
	SpotTypeDriveway SpotType = "driveway"
	SpotTypeGarage   SpotType = "garage"
	SpotTypeStreet   SpotType = "street"
)

// VehicleSize represents the size category of a vehicle.
type VehicleSize string

// VehicleSize values describe the supported vehicle sizes.
const (
	VehicleSizeCompact VehicleSize = "compact"
	VehicleSizeSUV     VehicleSize = "suv"
	VehicleSizeVan     VehicleSize = "van"
)

// BookingStatus represents the current state of a booking.
type BookingStatus string

// BookingStatus values describe the lifecycle of a booking.
const (
	BookingStatusPending   BookingStatus = "pending"
	BookingStatusActive    BookingStatus = "active"
	BookingStatusCompleted BookingStatus = "completed"
	BookingStatusCancelled BookingStatus = "cancelled"
)
