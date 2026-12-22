package service

import (
	"math"
	"strconv"
	"time"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/errs"
)

// BookingCurrency is the currency every booking is priced and paid in.
// parking-operation's listing rates carry no currency yet.
const BookingCurrency = "EUR"

const (
	hoursPerDay  = 24
	centsPerUnit = 100
)

// bookingPrice prices a booking from the listing's rates with the formula the
// app uses for the subtotal it shows before booking
// (frontend/src/app/booking/book-now.tsx), so the app shows what is charged:
// the hourly rate (or, for a listing without one, the daily rate / 24 rounded
// to cents) times the booked hours, rounded to cents. A booking shorter than
// the listing's minimum duration is rejected.
func bookingPrice(rate dto.ParkingRate, startTime, endTime time.Time) (entity.Money, error) {
	duration := endTime.Sub(startTime)
	if duration < time.Duration(rate.MinimumBookingDurationHours)*time.Hour {
		return entity.Money{}, errs.ErrValidationFailed(
			"this parking must be booked for at least " + strconv.Itoa(rate.MinimumBookingDurationHours) + " hour(s)")
	}

	var hourlyCents float64

	switch {
	case rate.HourlyRate != nil:
		hourlyCents = math.Round(*rate.HourlyRate * centsPerUnit)
	case rate.DailyRate != nil:
		hourlyCents = math.Round(*rate.DailyRate * centsPerUnit / hoursPerDay)
	default:
		return entity.Money{}, errs.ErrInvalidParkingPricing("the parking has no rate to price the booking with")
	}

	return entity.Money{AmountCents: int64(math.Round(hourlyCents * duration.Hours())), Currency: BookingCurrency}, nil
}
