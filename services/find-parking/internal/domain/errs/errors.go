package errs

import "errors"

// parking errors
var (
	ErrInvalidLatitude                    = errors.New("invalid latitude: must be between -90 and 90")
	ErrInvalidLongitude                   = errors.New("invalid longitude: must be between -180 and 180")
	ErrInvalidParkingSpotType             = errors.New("invalid parking spot type")
	ErrInvalidParkingMaxVehicleSize       = errors.New("invalid parking max vehicle size")
	ErrEmptyAddress                       = errors.New("address cannot be empty")
	ErrInvalidMinimumBookingDurationHours = errors.New("invalid minimum booking duration hours: must be at least 1")
	ErrInvalidParkingPricing              = errors.New("invalid parking pricing")
)
