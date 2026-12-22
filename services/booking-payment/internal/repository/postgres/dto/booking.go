// Package dto holds the rows the Postgres repositories read and write.
package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
)

// BookingDTO is a row of bookings.
type BookingDTO struct {
	ID             uuid.UUID
	ParkingID      uuid.UUID
	UserID         uuid.UUID
	OwnerID        uuid.UUID
	Status         string
	StartTime      time.Time
	EndTime        time.Time
	AmountCents    int64
	Currency       string
	ParkingTitle   string
	ParkingAddress string
	Latitude       float64
	Longitude      float64
	// CalledOffReason is nil unless the booking is cancelled or rejected.
	CalledOffReason *string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// FromBookingEntity returns the row of b.
func FromBookingEntity(b *aggregate.Booking) *BookingDTO {
	return &BookingDTO{
		ID:              b.ID.UUID(),
		ParkingID:       b.ParkingID.UUID(),
		UserID:          b.UserID.UUID(),
		OwnerID:         b.OwnerID.UUID(),
		Status:          string(b.Status),
		StartTime:       b.StartTime,
		EndTime:         b.EndTime,
		AmountCents:     b.Price.AmountCents,
		Currency:        b.Price.Currency,
		ParkingTitle:    b.Parking.Title,
		ParkingAddress:  b.Parking.Address,
		Latitude:        b.Parking.Latitude,
		Longitude:       b.Parking.Longitude,
		CalledOffReason: nil, // a booking is stored before it can be called off
		CreatedAt:       b.CreatedAt,
		UpdatedAt:       b.UpdatedAt,
	}
}

// ScanDest returns the scan destinations in the order of the repository's booking columns.
func (d *BookingDTO) ScanDest() []any {
	return []any{
		&d.ID, &d.ParkingID, &d.UserID, &d.OwnerID, &d.Status, &d.StartTime, &d.EndTime,
		&d.AmountCents, &d.Currency, &d.ParkingTitle, &d.ParkingAddress, &d.Latitude, &d.Longitude,
		&d.CalledOffReason, &d.CreatedAt, &d.UpdatedAt,
	}
}

// ToEntity returns the booking the row holds.
func (d *BookingDTO) ToEntity() *aggregate.Booking {
	var reason entity.CallOffReason
	if d.CalledOffReason != nil {
		reason = entity.CallOffReason(*d.CalledOffReason)
	}

	return &aggregate.Booking{
		ID:        entity.BookingID(d.ID),
		ParkingID: entity.ParkingID(d.ParkingID),
		UserID:    entity.UserID(d.UserID),
		OwnerID:   entity.UserID(d.OwnerID),
		Status:    entity.BookingStatus(d.Status),
		StartTime: d.StartTime,
		EndTime:   d.EndTime,
		Price:     entity.Money{AmountCents: d.AmountCents, Currency: d.Currency},
		Parking: entity.ParkingSnapshot{
			Title:     d.ParkingTitle,
			Address:   d.ParkingAddress,
			Latitude:  d.Latitude,
			Longitude: d.Longitude,
		},
		CalledOffReason: reason,
		CreatedAt:       d.CreatedAt,
		UpdatedAt:       d.UpdatedAt,
	}
}
