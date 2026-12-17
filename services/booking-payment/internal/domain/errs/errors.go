package errs

import "errors"

// booking errors
var (
	ErrInvalidBookingTime   = errors.New("invalid booking time")
	ErrInvalidBookingPrice  = errors.New("invalid booking price")
	ErrInvalidBookingStatus = errors.New("invalid booking status")
)
