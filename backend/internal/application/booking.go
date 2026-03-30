package application

import (
	"context"
	"time"

	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/google/uuid"
)

type BookingRepository interface {
	Create(ctx context.Context, booking *aggregates.Booking) (uuid.UUID, error)
	GetByID(ctx context.Context, bookingID entities.BookingID) (*aggregates.Booking, error)
	GetByUserID(ctx context.Context, userID entities.UserID, limit, offset uint64) ([]*aggregates.Booking, error)
	GetAll(ctx context.Context, filter *dto.BookingFilter, limit, offset uint64) ([]*aggregates.Booking, error)
	Delete(ctx context.Context, bookingID entities.BookingID) error
	ChangeStatus(ctx context.Context, bookingID entities.BookingID, status entities.BookingStatus) error
}

type BookingCache interface {
	GetBookingByID(ctx context.Context, id uuid.UUID) (*aggregates.Booking, error)
	SetBooking(ctx context.Context, booking *aggregates.Booking) error
	DeleteBooking(ctx context.Context, id uuid.UUID) error
	GetBookingsByUserID(ctx context.Context, userID uuid.UUID) ([]*aggregates.Booking, error)
	SetBookingsByUserID(ctx context.Context, userID uuid.UUID, bookings []*aggregates.Booking) error
	DeleteBookingsByUserID(ctx context.Context, userID uuid.UUID) error
	InvalidateBooking(ctx context.Context, bookingID uuid.UUID, userID uuid.UUID) error
}

type bookingService struct {
	repo  BookingRepository
	cache BookingCache
}

func NewBookingService(repo BookingRepository, cache BookingCache) *bookingService {
	return &bookingService{repo: repo, cache: cache}
}

func (s *bookingService) CreateBooking(ctx context.Context, parkingID, userID uuid.UUID, startTime, endTime time.Time, totalPrice float64) (*aggregates.Booking, error) {
	booking, err := aggregates.NewBooking(entities.ParkingID(parkingID), entities.UserID(userID), startTime, endTime, totalPrice)
	if err != nil {
		return nil, errs.NewAppError("invalid booking payload", errs.ErrorValidationFailed, err)
	}

	id, err := s.repo.Create(ctx, booking)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	booking.ID = entities.BookingID(id)

	if s.cache != nil {
		_ = s.cache.SetBooking(ctx, booking)
		_ = s.cache.DeleteBookingsByUserID(ctx, userID)
	}

	return booking, nil
}

func (s *bookingService) GetBookingByID(ctx context.Context, bookingID uuid.UUID) (*aggregates.Booking, error) {
	if s.cache != nil {
		if cached, err := s.cache.GetBookingByID(ctx, bookingID); err == nil {
			return cached, nil
		}
	}

	booking, err := s.repo.GetByID(ctx, entities.BookingID(bookingID))
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	if s.cache != nil {
		_ = s.cache.SetBooking(ctx, booking)
	}
	return booking, nil
}

func (s *bookingService) GetBookingsByUserID(ctx context.Context, userID uuid.UUID, limit, offset uint64) ([]*aggregates.Booking, error) {
	if offset == 0 && s.cache != nil {
		if cached, err := s.cache.GetBookingsByUserID(ctx, userID); err == nil {
			return cached, nil
		}
	}

	bookings, err := s.repo.GetByUserID(ctx, entities.UserID(userID), limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	if offset == 0 && s.cache != nil {
		_ = s.cache.SetBookingsByUserID(ctx, userID, bookings)
	}
	return bookings, nil
}

func (s *bookingService) GetAllBookings(ctx context.Context, filter *dto.BookingFilter, limit, offset uint64) ([]*aggregates.Booking, error) {
	bookings, err := s.repo.GetAll(ctx, filter, limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	return bookings, nil
}

func (s *bookingService) DeleteBooking(ctx context.Context, bookingID uuid.UUID) error {
	booking, err := s.GetBookingByID(ctx, bookingID)
	if err != nil {
		return err
	}

	if err = s.repo.Delete(ctx, entities.BookingID(bookingID)); err != nil {
		return errs.MapRepoError(err)
	}

	if s.cache != nil {
		_ = s.cache.InvalidateBooking(ctx, bookingID, booking.UserID.UUID())
	}
	return nil
}

func (s *bookingService) ChangeBookingStatus(ctx context.Context, bookingID uuid.UUID, status string) error {
	bookingStatus, err := entities.NewBookingStatusFromString(status)
	if err != nil {
		return errs.NewAppError("invalid booking status", errs.ErrorValidationFailed, err)
	}

	booking, err := s.GetBookingByID(ctx, bookingID)
	if err != nil {
		return err
	}

	if err = s.repo.ChangeStatus(ctx, entities.BookingID(bookingID), bookingStatus); err != nil {
		return errs.MapRepoError(err)
	}

	if s.cache != nil {
		_ = s.cache.InvalidateBooking(ctx, bookingID, booking.UserID.UUID())
	}
	return nil
}
