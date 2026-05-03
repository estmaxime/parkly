package entity

import "github.com/PureTeamLead/parkly/internal/domain/errs"

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusPaid      PaymentStatus = "paid"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusRefunded  PaymentStatus = "refunded"
	PaymentStatusCancelled PaymentStatus = "cancelled"
)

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

type BookingStatus string

const (
	BookingStatusPending   BookingStatus = "pending"
	BookingStatusActive    BookingStatus = "active"
	BookingStatusCompleted BookingStatus = "completed"
	BookingStatusCancelled BookingStatus = "cancelled"
	BookingStatusRejected  BookingStatus = "rejected"
)

type MessageStatus string

const (
	MessageStatusSent      MessageStatus = "sent"
	MessageStatusDelivered MessageStatus = "delivered"
	MessageStatusRead      MessageStatus = "read"
)

type UserRole string

const (
	AdminRole       UserRole = "admin"
	UserRoleRegular UserRole = "normal_user"
	OwnerRole       UserRole = "parking_owner"
)

func NewUserRoleFromString(s string) (UserRole, error) {
	switch s {
	case string(AdminRole):
		return AdminRole, nil
	case string(UserRoleRegular):
		return UserRoleRegular, nil
	case string(OwnerRole):
		return OwnerRole, nil
	default:
		return "", errs.ErrInvalidUserRole
	}
}

func NewBookingStatusFromString(s string) (BookingStatus, error) {
	switch s {
	case string(BookingStatusPending):
		return BookingStatusPending, nil
	case string(BookingStatusActive):
		return BookingStatusActive, nil
	case string(BookingStatusCompleted):
		return BookingStatusCompleted, nil
	case string(BookingStatusCancelled):
		return BookingStatusCancelled, nil
	case string(BookingStatusRejected):
		return BookingStatusRejected, nil
	default:
		return "", errs.ErrInvalidBookingStatus
	}
}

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

func (role UserRole) String() string {
	return string(role)
}

func (s SpotType) String() string {
	return string(s)
}

func (v VehicleSize) String() string {
	return string(v)
}

func (s BookingStatus) CanTransitionTo(next BookingStatus) bool {
	switch s {
	case BookingStatusPending:
		return next == BookingStatusActive || next == BookingStatusCancelled || next == BookingStatusRejected
	case BookingStatusActive:
		return next == BookingStatusCompleted || next == BookingStatusCancelled
	case BookingStatusCompleted, BookingStatusCancelled, BookingStatusRejected:
		return false
	default:
		return false
	}
}
