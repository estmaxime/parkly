package mocks

import (
	"context"

	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/google/uuid"
)

type FakeBookingRepo struct {
	CreateFn         func(ctx context.Context, booking *aggregate.Booking) (uuid.UUID, error)
	GetByIDFn        func(ctx context.Context, bookingID entity.BookingID) (*aggregate.Booking, error)
	GetByUserIDFn    func(ctx context.Context, userID entity.UserID, limit, offset uint64) ([]*aggregate.Booking, error)
	GetByParkingIDFn func(ctx context.Context, parkingID entity.ParkingID, limit, offset uint64) ([]*aggregate.Booking, error)
	GetAllFn         func(ctx context.Context, filter *dto.BookingFilter, limit, offset uint64) ([]*aggregate.Booking, error)
	DeleteFn         func(ctx context.Context, bookingID entity.BookingID) error
	ChangeStatusFn   func(ctx context.Context, bookingID entity.BookingID, status entity.BookingStatus) error
}

func (f *FakeBookingRepo) Create(ctx context.Context, booking *aggregate.Booking) (uuid.UUID, error) {
	if f.CreateFn != nil {
		return f.CreateFn(ctx, booking)
	}
	return uuid.Nil, nil
}

func (f *FakeBookingRepo) GetByID(ctx context.Context, bookingID entity.BookingID) (*aggregate.Booking, error) {
	if f.GetByIDFn != nil {
		return f.GetByIDFn(ctx, bookingID)
	}
	return nil, nil
}

func (f *FakeBookingRepo) GetByUserID(ctx context.Context, userID entity.UserID, limit, offset uint64) ([]*aggregate.Booking, error) {
	if f.GetByUserIDFn != nil {
		return f.GetByUserIDFn(ctx, userID, limit, offset)
	}
	return nil, nil
}

func (f *FakeBookingRepo) GetByParkingID(ctx context.Context, parkingID entity.ParkingID, limit, offset uint64) ([]*aggregate.Booking, error) {
	if f.GetByParkingIDFn != nil {
		return f.GetByParkingIDFn(ctx, parkingID, limit, offset)
	}
	return nil, nil
}

func (f *FakeBookingRepo) GetAll(ctx context.Context, filter *dto.BookingFilter, limit, offset uint64) ([]*aggregate.Booking, error) {
	if f.GetAllFn != nil {
		return f.GetAllFn(ctx, filter, limit, offset)
	}
	return nil, nil
}

func (f *FakeBookingRepo) Delete(ctx context.Context, bookingID entity.BookingID) error {
	if f.DeleteFn != nil {
		return f.DeleteFn(ctx, bookingID)
	}
	return nil
}

func (f *FakeBookingRepo) ChangeStatus(ctx context.Context, bookingID entity.BookingID, status entity.BookingStatus) error {
	if f.ChangeStatusFn != nil {
		return f.ChangeStatusFn(ctx, bookingID, status)
	}
	return nil
}

type FakeBookingCache struct {
	GetBookingByIDFn         func(ctx context.Context, id uuid.UUID) (*aggregate.Booking, error)
	SetBookingFn             func(ctx context.Context, booking *aggregate.Booking) error
	DeleteBookingFn          func(ctx context.Context, id uuid.UUID) error
	GetBookingsByUserIDFn    func(ctx context.Context, userID uuid.UUID) ([]*aggregate.Booking, error)
	SetBookingsByUserIDFn    func(ctx context.Context, userID uuid.UUID, bookings []*aggregate.Booking) error
	DeleteBookingsByUserIDFn func(ctx context.Context, userID uuid.UUID) error
	InvalidateBookingFn      func(ctx context.Context, bookingID uuid.UUID, userID uuid.UUID) error
}

func (f *FakeBookingCache) GetBookingByID(ctx context.Context, id uuid.UUID) (*aggregate.Booking, error) {
	if f.GetBookingByIDFn != nil {
		return f.GetBookingByIDFn(ctx, id)
	}
	return nil, errCacheMiss
}

func (f *FakeBookingCache) SetBooking(ctx context.Context, booking *aggregate.Booking) error {
	if f.SetBookingFn != nil {
		return f.SetBookingFn(ctx, booking)
	}
	return nil
}

func (f *FakeBookingCache) DeleteBooking(ctx context.Context, id uuid.UUID) error {
	if f.DeleteBookingFn != nil {
		return f.DeleteBookingFn(ctx, id)
	}
	return nil
}

func (f *FakeBookingCache) GetBookingsByUserID(ctx context.Context, userID uuid.UUID) ([]*aggregate.Booking, error) {
	if f.GetBookingsByUserIDFn != nil {
		return f.GetBookingsByUserIDFn(ctx, userID)
	}
	return nil, errCacheMiss
}

func (f *FakeBookingCache) SetBookingsByUserID(ctx context.Context, userID uuid.UUID, bookings []*aggregate.Booking) error {
	if f.SetBookingsByUserIDFn != nil {
		return f.SetBookingsByUserIDFn(ctx, userID, bookings)
	}
	return nil
}

func (f *FakeBookingCache) DeleteBookingsByUserID(ctx context.Context, userID uuid.UUID) error {
	if f.DeleteBookingsByUserIDFn != nil {
		return f.DeleteBookingsByUserIDFn(ctx, userID)
	}
	return nil
}

func (f *FakeBookingCache) InvalidateBooking(ctx context.Context, bookingID uuid.UUID, userID uuid.UUID) error {
	if f.InvalidateBookingFn != nil {
		return f.InvalidateBookingFn(ctx, bookingID, userID)
	}
	return nil
}

type FakeParkingBookingInvalidator struct {
	InvalidateParkingFn func(ctx context.Context, id uuid.UUID, ownerID uuid.UUID) error
}

func (f *FakeParkingBookingInvalidator) InvalidateParking(ctx context.Context, id uuid.UUID, ownerID uuid.UUID) error {
	if f.InvalidateParkingFn != nil {
		return f.InvalidateParkingFn(ctx, id, ownerID)
	}
	return nil
}
