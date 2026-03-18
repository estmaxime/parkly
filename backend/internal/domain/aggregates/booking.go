package aggregates

import (
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/PureTeamLead/parkly/internal/domain/errs"
	"time"

	"github.com/google/uuid"
)

// TODO: do we need gate code and parking instructions here?
// They are already present in parking, which the booking references

// Booking represents a reservation of a parking spot by a user.
type Booking struct {
	ID        uuid.UUID
	ParkingID entities.ParkingID
	OwnerID   entities.UserID
	Status    entities.BookingStatus
	StartTime time.Time
	EndTime   time.Time
	//GateCode            *string
	//ParkingInstructions *string
	TotalPrice float64
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func NewBooking(
	parkingID entities.ParkingID,
	ownerID entities.UserID,
	startTime time.Time,
	endTime time.Time,
	//gateCode *string,
	//parkingInstructions *string,
	totalPrice float64,
) *Booking {
	return &Booking{
		ID:         uuid.New(),
		ParkingID:  parkingID,
		OwnerID:    ownerID,
		Status:     entities.BookingStatusPending,
		StartTime:  startTime,
		EndTime:    endTime,
		TotalPrice: totalPrice,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}

func (b *Booking) UpdateStatus() {
	if b.Status == entities.BookingStatusPending && time.Now().After(b.StartTime) {
		b.Status = entities.BookingStatusActive
	}

	if b.Status == entities.BookingStatusActive && time.Now().After(b.EndTime) {
		b.Status = entities.BookingStatusCompleted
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
	b.Status = entities.BookingStatusCompleted
	b.UpdatedAt = time.Now()
	b.EndTime = endTime
}

func (b *Booking) MarkStarted(startTime time.Time) {
	b.Status = entities.BookingStatusActive
	b.UpdatedAt = time.Now()
}

func (b *Booking) Cancel() {
	b.Status = entities.BookingStatusCancelled
	b.UpdatedAt = time.Now()
}

func (b *Booking) IsActive() bool {
	return b.Status == entities.BookingStatusActive
}

func (b *Booking) validate() error {
	if b.StartTime.After(b.EndTime) {
		return errs.ErrInvalidBookingTime
	}

	if b.TotalPrice < 0 {
		return errs.ErrInvalidBookingPrice
	}

	return nil
}
