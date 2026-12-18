package application

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/domain/aggregate"
	"github.com/estmaxime/parkly/internal/domain/entity"
	"github.com/google/uuid"
)

const (
	bookingCancellationCutoff = 2 * time.Hour
	hoursPerDay               = 24
	centsPerUnit              = 100
)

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

// CreateBooking books a listing for userID. The price is computed here from the listing's rates
// (see bookingPrice), never taken from the client, and a booking shorter than the listing's
// minimum duration is rejected.
func (s *BookingService) CreateBooking(
	ctx context.Context, parkingID, userID uuid.UUID, startTime, endTime time.Time,
) (*dto.BookingInfo, error) {
	if !endTime.After(startTime) {
		return nil, errs.ErrValidationFailed("end_time must be after start_time")
	}

	parking, err := s.parkingRepo.GetParkingByID(ctx, parkingID)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	if parking == nil || parking.Parking == nil {
		return nil, errs.ErrParkingNotFound("the parking with the specified ID does not exist")
	}

	totalPrice, err := bookingPrice(parking.Parking.Rate, startTime, endTime)
	if err != nil {
		return nil, err
	}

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
	_ = s.parkingInvalidator.InvalidateParking(ctx, parkingID, parking.Parking.OwnerID.UUID())

	return s.bookingInfo(ctx, booking, parking, userID), nil
}

// GetBookingByID returns a booking. callerID decides whether the response carries the entry
// code (see canSeeEntryCode); checking that the caller may read the booking is up to the caller.
func (s *BookingService) GetBookingByID(ctx context.Context, bookingID, callerID uuid.UUID) (*dto.BookingInfo, error) {
	if cached, err := s.cache.GetBookingByID(ctx, bookingID); err == nil {
		return s.enrichBooking(ctx, cached, callerID), nil
	}

	booking, err := s.repo.GetByID(ctx, entity.BookingID(bookingID))
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	_ = s.cache.SetBooking(ctx, booking)

	return s.enrichBooking(ctx, booking, callerID), nil
}

// GetBookingsByUserID lists userID's bookings. callerID decides whether the responses carry the
// entry code (see canSeeEntryCode).
func (s *BookingService) GetBookingsByUserID(
	ctx context.Context, userID, callerID uuid.UUID, limit, offset uint64,
) ([]*dto.BookingInfo, error) {
	if offset == 0 {
		if cached, err := s.cache.GetBookingsByUserID(ctx, userID); err == nil {
			return s.enrichBookings(ctx, cached, callerID), nil
		}
	}

	bookings, err := s.repo.GetByUserID(ctx, entity.UserID(userID), limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	if offset == 0 {
		_ = s.cache.SetBookingsByUserID(ctx, userID, bookings)
	}

	return s.enrichBookings(ctx, bookings, callerID), nil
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

	return s.enrichBookings(ctx, bookings, callerID), nil
}

// GetAllBookings lists bookings for the admin view, which never carries entry codes.
func (s *BookingService) GetAllBookings(
	ctx context.Context,
	filter *dto.BookingFilter,
	limit, offset uint64,
) ([]*dto.BookingInfo, error) {
	bookings, err := s.repo.GetAll(ctx, filter, limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	return s.enrichBookings(ctx, bookings, uuid.Nil), nil
}

func (s *BookingService) DeleteBooking(ctx context.Context, bookingID uuid.UUID, callerID uuid.UUID, callerRole string) error {
	info, err := s.GetBookingByID(ctx, bookingID, callerID)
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
	s.invalidateParking(ctx, booking.ParkingID.UUID())
	return nil
}

func (s *BookingService) ChangeBookingStatus(ctx context.Context, bookingID uuid.UUID, status string, callerID uuid.UUID, callerRole string) error {
	bookingStatus, err := entity.NewBookingStatusFromString(status)
	if err != nil {
		return errs.NewAppError("invalid booking status", errs.ErrorValidationFailed, err)
	}

	info, err := s.GetBookingByID(ctx, bookingID, callerID)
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

// bookingPrice prices a booking from the listing's rates with the formula the app uses for the
// subtotal it shows before booking (frontend/src/app/booking/book-now.tsx), so the app shows what
// is charged: the hourly rate (or, for a listing without one, the daily rate / 24 rounded to
// cents) times the booked hours, rounded to cents. A booking shorter than the listing's minimum
// duration is rejected.
func bookingPrice(rate entity.ParkingRate, startTime, endTime time.Time) (float64, error) {
	duration := endTime.Sub(startTime)
	if duration < time.Duration(rate.MinimumBookingDurationHours)*time.Hour {
		return 0, errs.ErrValidationFailed(fmt.Sprintf(
			"this parking must be booked for at least %d hour(s)", rate.MinimumBookingDurationHours,
		))
	}

	var hourlyRate float64

	switch {
	case rate.HourlyRate != nil:
		hourlyRate = *rate.HourlyRate
	case rate.DailyRate != nil:
		hourlyRate = roundToCents(*rate.DailyRate / hoursPerDay)
	default:
		return 0, errs.ErrInvalidParkingPricing("the parking has no rate to price the booking with")
	}

	return roundToCents(hourlyRate * duration.Hours()), nil
}

func roundToCents(amount float64) float64 {
	return math.Round(amount*centsPerUnit) / centsPerUnit
}

// canSeeEntryCode reports whether a booking response may carry the listing's entry code: only
// the driver who made the booking gets it, and only while the booking is active.
func canSeeEntryCode(booking *aggregate.Booking, callerID uuid.UUID) bool {
	return booking.Status == entity.BookingStatusActive && booking.UserID.UUID() == callerID
}

// enrichBooking decorates a booking with coordinates and, for callerID if allowed, the entry
// code from the associated parking spot. Parking lookup failures are silently ignored so that a
// missing or deleted parking does not break the booking response.
func (s *BookingService) enrichBooking(
	ctx context.Context, booking *aggregate.Booking, callerID uuid.UUID,
) *dto.BookingInfo {
	parking, err := s.parkingRepo.GetParkingByID(ctx, booking.ParkingID.UUID())
	if err != nil {
		parking = nil
	}

	return s.bookingInfo(ctx, booking, parking, callerID)
}

// bookingInfo builds the response for booking from its already loaded parking, which may be nil.
func (s *BookingService) bookingInfo(
	ctx context.Context, booking *aggregate.Booking, parking *dto.Parking, callerID uuid.UUID,
) *dto.BookingInfo {
	info := &dto.BookingInfo{Booking: booking}

	if parking != nil && parking.Parking != nil {
		if parking.Parking.Rules != nil && canSeeEntryCode(booking, callerID) {
			info.EntryCode = parking.Parking.Rules.EntryCode
		}

		if parking.Parking.Location != nil {
			info.Latitude = parking.Parking.Location.Latitude
			info.Longitude = parking.Parking.Location.Longitude
		}
	}

	s.attachRenterName(ctx, info)

	return info
}

func (s *BookingService) enrichBookings(
	ctx context.Context, bookings []*aggregate.Booking, callerID uuid.UUID,
) []*dto.BookingInfo {
	infos := make([]*dto.BookingInfo, 0, len(bookings))
	for _, b := range bookings {
		infos = append(infos, s.enrichBooking(ctx, b, callerID))
	}
	return infos
}

// invalidateParking evicts the listing's cached entries after its bookings changed: the listing
// itself, its owner's list (it carries total_bookings) and the explore list. The owner is looked
// up; if that fails, the listing and the explore list are still evicted.
func (s *BookingService) invalidateParking(ctx context.Context, parkingID uuid.UUID) {
	ownerID := uuid.Nil

	if parking, err := s.parkingRepo.GetParkingByID(ctx, parkingID); err == nil && parking != nil && parking.Parking != nil {
		ownerID = parking.Parking.OwnerID.UUID()
	}

	_ = s.parkingInvalidator.InvalidateParking(ctx, parkingID, ownerID)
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
