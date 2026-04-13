package mocks

import (
	"context"
	"time"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/google/uuid"
)

type FakeBookingService struct {
	CreateBookingFn          func(ctx context.Context, parkingID, userID uuid.UUID, startTime, endTime time.Time, totalPrice float64) (*aggregate.Booking, error)
	GetBookingByIDFn         func(ctx context.Context, bookingID uuid.UUID) (*aggregate.Booking, error)
	GetBookingsByUserIDFn    func(ctx context.Context, userID uuid.UUID, limit, offset uint64) ([]*aggregate.Booking, error)
	GetBookingsByParkingIDFn func(ctx context.Context, parkingID uuid.UUID, limit, offset uint64) ([]*aggregate.Booking, error)
	GetAllBookingsFn         func(ctx context.Context, filter *appdto.BookingFilter, limit, offset uint64) ([]*aggregate.Booking, error)
	DeleteBookingFn          func(ctx context.Context, bookingID uuid.UUID) error
	ChangeBookingStatusFn    func(ctx context.Context, bookingID uuid.UUID, status string) error
}

func (f *FakeBookingService) CreateBooking(ctx context.Context, parkingID, userID uuid.UUID, startTime, endTime time.Time, totalPrice float64) (*aggregate.Booking, error) {
	if f.CreateBookingFn != nil {
		return f.CreateBookingFn(ctx, parkingID, userID, startTime, endTime, totalPrice)
	}
	return nil, nil
}

func (f *FakeBookingService) GetBookingByID(ctx context.Context, bookingID uuid.UUID) (*aggregate.Booking, error) {
	if f.GetBookingByIDFn != nil {
		return f.GetBookingByIDFn(ctx, bookingID)
	}
	return nil, nil
}

func (f *FakeBookingService) GetBookingsByUserID(ctx context.Context, userID uuid.UUID, limit, offset uint64) ([]*aggregate.Booking, error) {
	if f.GetBookingsByUserIDFn != nil {
		return f.GetBookingsByUserIDFn(ctx, userID, limit, offset)
	}
	return nil, nil
}

func (f *FakeBookingService) GetBookingsByParkingID(ctx context.Context, parkingID uuid.UUID, limit, offset uint64) ([]*aggregate.Booking, error) {
	if f.GetBookingsByParkingIDFn != nil {
		return f.GetBookingsByParkingIDFn(ctx, parkingID, limit, offset)
	}
	return nil, nil
}

func (f *FakeBookingService) GetAllBookings(ctx context.Context, filter *appdto.BookingFilter, limit, offset uint64) ([]*aggregate.Booking, error) {
	if f.GetAllBookingsFn != nil {
		return f.GetAllBookingsFn(ctx, filter, limit, offset)
	}
	return nil, nil
}

func (f *FakeBookingService) DeleteBooking(ctx context.Context, bookingID uuid.UUID) error {
	if f.DeleteBookingFn != nil {
		return f.DeleteBookingFn(ctx, bookingID)
	}
	return nil
}

func (f *FakeBookingService) ChangeBookingStatus(ctx context.Context, bookingID uuid.UUID, status string) error {
	if f.ChangeBookingStatusFn != nil {
		return f.ChangeBookingStatusFn(ctx, bookingID, status)
	}
	return nil
}
