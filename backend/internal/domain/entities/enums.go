package entities

type SpotType string

const (
	SpotTypeDriveway SpotType = "driveway"
	SpotTypeGarage   SpotType = "garage"
	SpotTypeStreet   SpotType = "street"
)

type VehicleSize string

const (
	VehicleSizeCompact VehicleSize = "compact"
	VehicleSizeSUV     VehicleSize = "suv"
	VehicleSizeVan     VehicleSize = "van"
)

type BookingStatus string

const (
	BookingStatusPending   BookingStatus = "pending"
	BookingStatusActive    BookingStatus = "active"
	BookingStatusCompleted BookingStatus = "completed"
	BookingStatusCancelled BookingStatus = "cancelled"
)

type UserRole string

const (
	AdminRole       UserRole = "admin"
	UserRoleRegular UserRole = "normal_user"
	OwnerRole       UserRole = "parking_owner"
)
