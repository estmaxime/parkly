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

// ParkingReader is the narrow parking-repo slice that BookingService needs
// to fetch entry code and location for booking responses.
type ParkingReader interface {
	GetParkingByID(ctx context.Context, id uuid.UUID) (*dto.Parking, error)
}

type BookingService struct {
	repo               BookingRepository
	cache              BookingCache
	parkingInvalidator ParkingBookingInvalidatorCache
	parkingRepo        ParkingReader
}

func NewBookingService(
	repo BookingRepository,
	cache BookingCache,
	parkingInvalidator ParkingInvalidatorCache,
	parkingRepo ParkingReader,
) *BookingService {
	return &BookingService{
		repo:               repo,
		cache:              cache,
		parkingInvalidator: parkingInvalidator,
		parkingRepo:        parkingRepo,
	}
}

func (s *BookingService) CreateBooking(ctx context.Context, parkingID, userID uuid.UUID, startTime, endTime time.Time, totalPrice float64) (*dto.BookingInfo, error) {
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

	return s.enrichBooking(ctx, booking), nil
}

func (s *BookingService) GetBookingByID(ctx context.Context, bookingID uuid.UUID) (*dto.BookingInfo, error) {
	if cached, err := s.cache.GetBookingByID(ctx, bookingID); err == nil {
		return s.enrichBooking(ctx, cached), nil
	}

	booking, err := s.repo.GetByID(ctx, entity.BookingID(bookingID))
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	_ = s.cache.SetBooking(ctx, booking)
	return s.enrichBooking(ctx, booking), nil
}

func (s *BookingService) GetBookingsByUserID(ctx context.Context, userID uuid.UUID, limit, offset uint64) ([]*dto.BookingInfo, error) {
	if offset == 0 {
		if cached, err := s.cache.GetBookingsByUserID(ctx, userID); err == nil {
			return s.enrichBookings(ctx, cached), nil
		}
	}

	bookings, err := s.repo.GetByUserID(ctx, entity.UserID(userID), limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	if offset == 0 {
		_ = s.cache.SetBookingsByUserID(ctx, userID, bookings)
	}
	return s.enrichBookings(ctx, bookings), nil
}

func (s *BookingService) GetBookingsByParkingID(ctx context.Context, parkingID uuid.UUID, limit, offset uint64) ([]*dto.BookingInfo, error) {
	bookings, err := s.repo.GetByParkingID(ctx, entity.ParkingID(parkingID), limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	return s.enrichBookings(ctx, bookings), nil
}

func (s *BookingService) GetAllBookings(ctx context.Context, filter *dto.BookingFilter, limit, offset uint64) ([]*dto.BookingInfo, error) {
	bookings, err := s.repo.GetAll(ctx, filter, limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	return s.enrichBookings(ctx, bookings), nil
}

func (s *BookingService) DeleteBooking(ctx context.Context, bookingID uuid.UUID) error {
	info, err := s.GetBookingByID(ctx, bookingID)
	if err != nil {
		return err
	}
	booking := info.Booking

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

	info, err := s.GetBookingByID(ctx, bookingID)
	if err != nil {
		return err
	}
	booking := info.Booking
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

// enrichBooking decorates a booking with entry code and coordinates from the
// associated parking spot. Parking lookup failures are silently ignored so
// that a missing or deleted parking does not break the booking response.
func (s *BookingService) enrichBooking(ctx context.Context, booking *aggregate.Booking) *dto.BookingInfo {
	info := &dto.BookingInfo{Booking: booking}
	parking, err := s.parkingRepo.GetParkingByID(ctx, booking.ParkingID.UUID())
	if err != nil || parking == nil || parking.Parking == nil {
		return info
	}
	if parking.Parking.Rules != nil {
		info.EntryCode = parking.Parking.Rules.EntryCode
	}
	if parking.Parking.Location != nil {
		info.Latitude = parking.Parking.Location.Latitude
		info.Longitude = parking.Parking.Location.Longitude
	}
	return info
}

func (s *BookingService) enrichBookings(ctx context.Context, bookings []*aggregate.Booking) []*dto.BookingInfo {
	infos := make([]*dto.BookingInfo, 0, len(bookings))
	for _, b := range bookings {
		infos = append(infos, s.enrichBooking(ctx, b))
	}
	return infos
}
