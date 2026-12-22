// Package errs holds the domain's validation errors.
package errs

import "errors"

// Booking errors.
var (
	ErrInvalidBookingTime   = errors.New("invalid booking time")
	ErrInvalidBookingPrice  = errors.New("invalid booking price")
	ErrInvalidBookingStatus = errors.New("invalid booking status")
	ErrInvalidCurrency      = errors.New("invalid currency")
)
