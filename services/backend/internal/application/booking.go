package application

import (
	"context"
	"strings"
	"time"

	"github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/google/uuid"
)

const bookingCancellationCutoff = 2 * time.Hour

type BookingRepository interface {
	Create(ctx context.Context, booking *aggregate.Booking) (uuid.UUID, error)
	GetByID(ctx context.Context, bookingID entity.BookingID) (*aggregate.Booking, error)
	GetByUserID(ctx context.Context, userID entity.UserID, limit, offset uint64) ([]*aggregate.Booking, error)
	GetByParkingID(ctx context.Context, parkingID entity.ParkingID, limit, offset uint64) ([]*aggregate.Booking, error)
	GetAll(ctx context.Context, filter *dto.BookingFilter, limit, offset uint64) ([]*aggregate.Booking, error)
	Delete(ctx context.Context, bookingID entity.BookingID) error
	ChangeStatus(ctx context.Context, bookingID entity.BookingID, status entity.BookingStatus) error
	GetPendingOverlappingBookings(ctx context.Context, parkingID entity.ParkingID, start, end time.Time, excludeID entity.BookingID) ([]*aggregate.Booking, error)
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

type BookingUserReader interface {
	GetByID(ctx context.Context, userID entity.UserID) (*entity.User, error)
}

type BookingPaymentRefunder interface {
	RefundBookingPayment(ctx context.Context, booking *aggregate.Booking) error
}

type BookingService struct {
	repo               BookingRepository
	cache              BookingCache
	parkingInvalidator ParkingBookingInvalidatorCache
	parkingRepo        ParkingReader
	userRepo           BookingUserReader
	paymentRefunder    BookingPaymentRefunder
	now                func() time.Time
}

func NewBookingService(
	repo BookingRepository,
	cache BookingCache,
	parkingInvalidator ParkingBookingInvalidatorCache,
	parkingRepo ParkingReader,
	userRepo BookingUserReader,
	paymentRefunder BookingPaymentRefunder,
) *BookingService {
	return &BookingService{
		repo:               repo,
		cache:              cache,
		parkingInvalidator: parkingInvalidator,
		parkingRepo:        parkingRepo,
		userRepo:           userRepo,
		paymentRefunder:    paymentRefunder,
		now:                time.Now,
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

func (s *BookingService) GetBookingsByParkingID(ctx context.Context, parkingID uuid.UUID, callerID uuid.UUID, callerRole string, limit, offset uint64) ([]*dto.BookingInfo, error) {
	if callerRole != string(entity.AdminRole) {
		parking, err := s.parkingRepo.GetParkingByID(ctx, parkingID)
		if err != nil {
			return nil, errs.MapRepoError(err)
		}
		if parking.Parking.OwnerID.UUID() != callerID {
			return nil, errs.ErrNotOwner("only the parking owner or admin can list bookings for a parking")
		}
	}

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

func (s *BookingService) DeleteBooking(ctx context.Context, bookingID uuid.UUID, callerID uuid.UUID, callerRole string) error {
	info, err := s.GetBookingByID(ctx, bookingID)
	if err != nil {
		return err
	}
	booking := info.Booking

	if callerRole != string(entity.AdminRole) && booking.UserID.UUID() != callerID {
		return errs.ErrNotOwner("only the booking owner or admin can delete a booking")
	}

	if err = s.repo.Delete(ctx, entity.BookingID(bookingID)); err != nil {
		return errs.MapRepoError(err)
	}

	_ = s.cache.InvalidateBooking(ctx, bookingID, booking.UserID.UUID())
	_ = s.parkingInvalidator.InvalidateParking(ctx, booking.ParkingID.UUID(), booking.UserID.UUID())
	return nil
}

func (s *BookingService) ChangeBookingStatus(ctx context.Context, bookingID uuid.UUID, status string, callerID uuid.UUID, callerRole string) error {
	bookingStatus, err := entity.NewBookingStatusFromString(status)
	if err != nil {
		return errs.NewAppError("invalid booking status", errs.ErrorValidationFailed, err)
	}

	info, err := s.GetBookingByID(ctx, bookingID)
	if err != nil {
		return err
	}
	booking := info.Booking

	isAdmin := callerRole == string(entity.AdminRole)

	switch bookingStatus {
	case entity.BookingStatusCancelled:
		if !isAdmin && booking.UserID.UUID() != callerID {
			return errs.ErrNotOwner("only the booking owner or admin can cancel a booking")
		}
		if !isAdmin && !canCancelBooking(booking, s.currentTime()) {
			return errs.ErrValidationFailed("booking cannot be cancelled within two hours of start time")
		}
	case entity.BookingStatusActive, entity.BookingStatusRejected:
		if !isAdmin {
			parking, pErr := s.parkingRepo.GetParkingByID(ctx, booking.ParkingID.UUID())
			if pErr != nil || parking == nil || parking.Parking == nil || parking.Parking.OwnerID.UUID() != callerID {
				return errs.ErrNotOwner("only the parking owner or admin can confirm or reject bookings")
			}
		}
	case entity.BookingStatusCompleted:
		if !isAdmin {
			return errs.ErrNotOwner("only admin can mark bookings as completed")
		}
	}

	if !booking.Status.CanTransitionTo(bookingStatus) {
		return errs.NewAppError("invalid booking status transition", errs.ErrorValidationFailed, nil)
	}

	if bookingStatusRefundsPayment(bookingStatus) && s.paymentRefunder != nil {
		if err = s.paymentRefunder.RefundBookingPayment(ctx, booking); err != nil {
			return err
		}
	}

	// Pre-fetch pending bookings that the DB trigger will reject when confirming.
	var toInvalidate []*aggregate.Booking
	if bookingStatus == entity.BookingStatusActive {
		toInvalidate, _ = s.repo.GetPendingOverlappingBookings(
			ctx,
			booking.ParkingID,
			booking.StartTime,
			booking.EndTime,
			entity.BookingID(bookingID),
		)
	}

	if err = s.repo.ChangeStatus(ctx, entity.BookingID(bookingID), bookingStatus); err != nil {
		return errs.MapRepoError(err)
	}

	booking.Status = bookingStatus
	_ = s.cache.SetBooking(ctx, booking)
	_ = s.cache.DeleteBookingsByUserID(ctx, booking.UserID.UUID())

	// Evict caches for bookings the trigger just rejected.
	for _, b := range toInvalidate {
		_ = s.cache.InvalidateBooking(ctx, b.ID.UUID(), b.UserID.UUID())
	}

	return nil
}

func (s *BookingService) currentTime() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

func canCancelBooking(booking *aggregate.Booking, now time.Time) bool {
	if booking == nil {
		return false
	}
	return now.Before(booking.StartTime.Add(-bookingCancellationCutoff))
}

func bookingStatusRefundsPayment(status entity.BookingStatus) bool {
	return status == entity.BookingStatusCancelled || status == entity.BookingStatusRejected
}

// enrichBooking decorates a booking with entry code and coordinates from the
// associated parking spot. Parking lookup failures are silently ignored so
// that a missing or deleted parking does not break the booking response.
func (s *BookingService) enrichBooking(ctx context.Context, booking *aggregate.Booking) *dto.BookingInfo {
	info := &dto.BookingInfo{Booking: booking}
	parking, err := s.parkingRepo.GetParkingByID(ctx, booking.ParkingID.UUID())
	if err != nil || parking == nil || parking.Parking == nil {
		s.attachRenterName(ctx, info)
		return info
	}
	if parking.Parking.Rules != nil {
		info.EntryCode = parking.Parking.Rules.EntryCode
	}
	if parking.Parking.Location != nil {
		info.Latitude = parking.Parking.Location.Latitude
		info.Longitude = parking.Parking.Location.Longitude
	}
	s.attachRenterName(ctx, info)
	return info
}

func (s *BookingService) enrichBookings(ctx context.Context, bookings []*aggregate.Booking) []*dto.BookingInfo {
	infos := make([]*dto.BookingInfo, 0, len(bookings))
	for _, b := range bookings {
		infos = append(infos, s.enrichBooking(ctx, b))
	}
	return infos
}

func (s *BookingService) attachRenterName(ctx context.Context, info *dto.BookingInfo) {
	if info == nil || info.Booking == nil {
		return
	}

	if renterName := s.lookupRenterName(ctx, info.Booking.UserID); renterName != "" {
		info.RenterName = &renterName
	}
}

func (s *BookingService) lookupRenterName(ctx context.Context, userID entity.UserID) string {
	if s.userRepo == nil {
		return ""
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		return ""
	}

	fullName := strings.TrimSpace(user.Firstname + " " + user.Lastname)
	if fullName != "" {
		return fullName
	}

	return strings.TrimSpace(user.Email)
}
