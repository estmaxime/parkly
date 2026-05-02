package application

//go:generate go run go.uber.org/mock/mockgen -source=booking.go -destination=mocks/booking.go -package=mocks

import (
	"context"
	"time"

	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/google/uuid"
)

type BookingRepository interface {
	Create(ctx context.Context, booking *aggregate.Booking) (uuid.UUID, error)
	GetByID(ctx context.Context, bookingID entity.BookingID) (*aggregate.Booking, error)
	GetByUserID(ctx context.Context, userID entity.UserID, limit, offset uint64) ([]*aggregate.Booking, error)
	GetByParkingID(ctx context.Context, parkingID entity.ParkingID, limit, offset uint64) ([]*aggregate.Booking, error)
	GetAll(ctx context.Context, filter *dto.BookingFilter, limit, offset uint64) ([]*aggregate.Booking, error)
	Delete(ctx context.Context, bookingID entity.BookingID) error
	ChangeStatus(ctx context.Context, bookingID entity.BookingID, status entity.BookingStatus) error
}

type BookingCache interface {
	GetBookingByID(ctx context.Context, id uuid.UUID) (*aggregate.Booking, error)
	SetBooking(ctx context.Context, booking *aggregate.Booking) error
	DeleteBooking(ctx context.Context, id uuid.UUID) error
	GetBookingsByUserID(ctx context.Context, userID uuid.UUID) ([]*aggregate.Booking, error)
	SetBookingsByUserID(ctx context.Context, userID uuid.UUID, bookings []*aggregate.Booking) error
	DeleteBookingsByUserID(ctx context.Context, userID uuid.UUID) error
	InvalidateBooking(ctx context.Context, bookingID uuid.UUID, userID uuid.UUID) error
}

type ParkingBookingInvalidatorCache interface {
	InvalidateParking(ctx context.Context, id uuid.UUID, ownerID uuid.UUID) error
}

type BookingService struct {
	repo               BookingRepository
	cache              BookingCache
	parkingInvalidator ParkingBookingInvalidatorCache
}

func NewBookingService(repo BookingRepository, cache BookingCache, parkingInvalidator ParkingInvalidatorCache) *BookingService {
	return &BookingService{repo: repo, cache: cache, parkingInvalidator: parkingInvalidator}
}

func (s *BookingService) CreateBooking(ctx context.Context, parkingID, userID uuid.UUID, startTime, endTime time.Time, totalPrice float64) (*aggregate.Booking, error) {
	booking, err := aggregate.NewBooking(entity.ParkingID(parkingID), entity.UserID(userID), startTime, endTime, totalPrice)
	if err != nil {
		return nil, errs.NewAppError("invalid booking payload", errs.ErrorValidationFailed, err)
	}

	id, err := s.repo.Create(ctx, booking)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	booking.ID = entity.BookingID(id)

	_ = s.cache.SetBooking(ctx, booking)
	_ = s.cache.DeleteBookingsByUserID(ctx, userID)
	_ = s.parkingInvalidator.InvalidateParking(ctx, parkingID, userID)

	return booking, nil
}

func (s *BookingService) GetBookingByID(ctx context.Context, bookingID uuid.UUID) (*aggregate.Booking, error) {
	if cached, err := s.cache.GetBookingByID(ctx, bookingID); err == nil {
		return cached, nil
	}

	booking, err := s.repo.GetByID(ctx, entity.BookingID(bookingID))
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	_ = s.cache.SetBooking(ctx, booking)
	return booking, nil
}

func (s *BookingService) GetBookingsByUserID(ctx context.Context, userID uuid.UUID, limit, offset uint64) ([]*aggregate.Booking, error) {
	if offset == 0 {
		if cached, err := s.cache.GetBookingsByUserID(ctx, userID); err == nil {
			return cached, nil
		}
	}

	bookings, err := s.repo.GetByUserID(ctx, entity.UserID(userID), limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	if offset == 0 {
		_ = s.cache.SetBookingsByUserID(ctx, userID, bookings)
	}
	return bookings, nil
}

func (s *BookingService) GetBookingsByParkingID(ctx context.Context, parkingID uuid.UUID, limit, offset uint64) ([]*aggregate.Booking, error) {
	bookings, err := s.repo.GetByParkingID(ctx, entity.ParkingID(parkingID), limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	return bookings, nil
}

func (s *BookingService) GetAllBookings(ctx context.Context, filter *dto.BookingFilter, limit, offset uint64) ([]*aggregate.Booking, error) {
	bookings, err := s.repo.GetAll(ctx, filter, limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	return bookings, nil
}

func (s *BookingService) DeleteBooking(ctx context.Context, bookingID uuid.UUID) error {
	booking, err := s.GetBookingByID(ctx, bookingID)
	if err != nil {
		return err
	}

	if err = s.repo.Delete(ctx, entity.BookingID(bookingID)); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.InvalidateBooking(ctx, bookingID, booking.UserID.UUID())
	_ = s.parkingInvalidator.InvalidateParking(ctx, booking.ParkingID.UUID(), booking.UserID.UUID())
	return nil
}

func (s *BookingService) ChangeBookingStatus(ctx context.Context, bookingID uuid.UUID, status string) error {
	bookingStatus, err := entity.NewBookingStatusFromString(status)
	if err != nil {
		return errs.NewAppError("invalid booking status", errs.ErrorValidationFailed, err)
	}

	booking, err := s.GetBookingByID(ctx, bookingID)
	if err != nil {
		return err
	}
	if !booking.Status.CanTransitionTo(bookingStatus) {
		return errs.NewAppError("invalid booking status transition", errs.ErrorValidationFailed, nil)
	}

	if err = s.repo.ChangeStatus(ctx, entity.BookingID(bookingID), bookingStatus); err != nil {
		return errs.MapRepoError(err)
	}

	booking.Status = bookingStatus
	_ = s.cache.SetBooking(ctx, booking)
	_ = s.cache.DeleteBookingsByUserID(ctx, booking.UserID.UUID())
	return nil
}
