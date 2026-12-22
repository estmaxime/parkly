// Package aggregate holds the booking aggregate.
package aggregate

import (
	"time"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/errs"
)

// Booking represents a reservation of a parking spot by a user.
type Booking struct {
	ID        entity.BookingID
	ParkingID entity.ParkingID
	// UserID is the driver, who made the booking.
	UserID entity.UserID
	// OwnerID is the listing's owner when it was booked.
	OwnerID   entity.UserID
	Status    entity.BookingStatus
	StartTime time.Time
	EndTime   time.Time
	// Price is set by the service from the listing's rates when the booking is made.
	Price entity.Money
	// Parking is the listing as it was when it was booked.
	Parking entity.ParkingSnapshot
	// CalledOffReason is empty unless the booking is cancelled or rejected.
	CalledOffReason entity.CallOffReason
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// NewBooking returns a pending booking of ownerID's listing parkingID by userID
// for [startTime, endTime) at price.
func NewBooking(
	parkingID entity.ParkingID,
	userID entity.UserID,
	ownerID entity.UserID,
	startTime time.Time,
	endTime time.Time,
	price entity.Money,
	parking entity.ParkingSnapshot,
) (*Booking, error) {
	now := time.Now()
	b := &Booking{
		ID:              entity.NewBookingID(),
		ParkingID:       parkingID,
		UserID:          userID,
		OwnerID:         ownerID,
		Status:          entity.BookingStatusPending,
		StartTime:       startTime,
		EndTime:         endTime,
		Price:           price,
		Parking:         parking,
		CalledOffReason: "",
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := b.validate(); err != nil {
		return nil, err
	}

	return b, nil
}

func (b *Booking) validate() error {
	if !b.EndTime.After(b.StartTime) {
		return errs.ErrInvalidBookingTime
	}

	if b.Price.AmountCents <= 0 {
		return errs.ErrInvalidBookingPrice
	}

	return b.Price.Validate()
}
