package entity

import (
	"regexp"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/errs"
)

// currencyPattern is an ISO 4217 code, as the Money schema of the API spells it.
var currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

// Money is an amount in the currency's smallest unit (cents for EUR).
type Money struct {
	AmountCents int64
	Currency    string
}

// Validate reports whether m has a non-negative amount and an ISO 4217 currency.
func (m Money) Validate() error {
	if m.AmountCents < 0 {
		return errs.ErrInvalidBookingPrice
	}

	if !currencyPattern.MatchString(m.Currency) {
		return errs.ErrInvalidCurrency
	}

	return nil
}

// ParkingSnapshot is the listing as it was when it was booked: the booking
// keeps showing it if the listing changes or goes away.
type ParkingSnapshot struct {
	Title     string
	Address   string
	Latitude  float64
	Longitude float64
}
