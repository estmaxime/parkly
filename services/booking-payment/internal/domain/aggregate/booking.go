package aggregate

import (
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/errs"
	"time"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
)

// Booking represents a reservation of a parking spot by a user.
type Booking struct {
	ID         entity.BookingID
	ParkingID  entity.ParkingID
	UserID     entity.UserID
	Status     entity.BookingStatus
	StartTime  time.Time
	EndTime    time.Time
	TotalPrice float64
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func NewBooking(
	parkingID entity.ParkingID,
	userID entity.UserID,
	startTime time.Time,
	endTime time.Time,
	totalPrice float64,
) (*Booking, error) {
	b := &Booking{
		ID:         entity.NewBookingID(),
		ParkingID:  parkingID,
		UserID:     userID,
		Status:     entity.BookingStatusPending,
		StartTime:  startTime,
		EndTime:    endTime,
		TotalPrice: totalPrice,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := b.validate(); err != nil {
		return nil, err
	}
	return b, nil
}

func (b *Booking) UpdateStatus() {
	if b.Status == entity.BookingStatusPending && time.Now().After(b.StartTime) {
		b.Status = entity.BookingStatusActive
	}

	if b.Status == entity.BookingStatusActive && time.Now().After(b.EndTime) {
		b.Status = entity.BookingStatusCompleted
	}
}

func (b *Booking) UpdateStartTime(startTime time.Time) {
	b.StartTime = startTime
	b.UpdatedAt = time.Now()
}

func (b *Booking) UpdateEndTime(endTime time.Time) {
	b.EndTime = endTime
	b.UpdatedAt = time.Now()
}

func (b *Booking) MarkEnded(endTime time.Time) {
	b.Status = entity.BookingStatusCompleted
	b.UpdatedAt = time.Now()
	b.EndTime = endTime
}

func (b *Booking) MarkStarted(startTime time.Time) {
	b.Status = entity.BookingStatusActive
	b.StartTime = startTime
	b.UpdatedAt = time.Now()
}

func (b *Booking) Cancel() {
	b.Status = entity.BookingStatusCancelled
	b.UpdatedAt = time.Now()
}

func (b *Booking) IsActive() bool {
	return b.Status == entity.BookingStatusActive
}

func (b *Booking) validate() error {
	if b.StartTime.After(b.EndTime) {
		return errs.ErrInvalidBookingTime
	}
	if b.TotalPrice <= 0 {
		return errs.ErrInvalidBookingPrice
	}
	return nil
}
