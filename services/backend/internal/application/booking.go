package application

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/domain/aggregate"
	"github.com/estmaxime/parkly/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/internal/infrastructure/repository/errs"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	bookingCancellationCutoff = 2 * time.Hour
	hoursPerDay               = 24
	centsPerUnit              = 100

	// rejectedRefundsTimeout is how long a confirm spends on refunding the bookings rejected with it.
	// It fits into the HTTP server's 15-second write timeout; what isn't refunded by then is left to
	// RefundJob.
	rejectedRefundsTimeout = 8 * time.Second
)

type BookingRepository interface {
	Create(ctx context.Context, booking *aggregate.Booking) (uuid.UUID, error)
	GetByID(ctx context.Context, bookingID entity.BookingID) (*aggregate.Booking, error)
	GetByUserID(ctx context.Context, userID entity.UserID, limit, offset uint64) ([]*aggregate.Booking, error)
	GetByParkingID(ctx context.Context, parkingID entity.ParkingID, limit, offset uint64) ([]*aggregate.Booking, error)
	GetAll(ctx context.Context, filter *dto.BookingFilter, limit, offset uint64) ([]*aggregate.Booking, error)
	Delete(ctx context.Context, bookingID entity.BookingID) error
	ChangeStatus(ctx context.Context, bookingID entity.BookingID, from, to entity.BookingStatus) error
	// Confirm moves a booking from pending to active and returns the overlapping pending bookings that
	// were rejected with it.
	Confirm(ctx context.Context, bookingID entity.BookingID) ([]*aggregate.Booking, error)
	GetOpenByAccount(ctx context.Context, userID entity.UserID, now time.Time) ([]*aggregate.Booking, error)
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
	l                  *zap.Logger
}

func NewBookingService(
	repo BookingRepository,
	cache BookingCache,
	parkingInvalidator ParkingBookingInvalidatorCache,
	parkingRepo ParkingReader,
	userRepo BookingUserReader,
	paymentRefunder BookingPaymentRefunder,
	l *zap.Logger,
) *BookingService {
	if l == nil {
		l = zap.NewNop()
	}

	return &BookingService{
		repo:               repo,
		cache:              cache,
		parkingInvalidator: parkingInvalidator,
		parkingRepo:        parkingRepo,
		userRepo:           userRepo,
		paymentRefunder:    paymentRefunder,
		now:                time.Now,
		l:                  l,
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

	previousStatus := booking.Status
	if !previousStatus.CanTransitionTo(bookingStatus) {
		return errs.NewAppError("invalid booking status transition", errs.ErrorValidationFailed, nil)
	}

	if bookingStatus == entity.BookingStatusActive {
		return s.confirm(ctx, booking)
	}

	if err := s.changeStatusAndRefund(ctx, booking, bookingStatus); err != nil {
		return err
	}

	booking.Status = bookingStatus
	_ = s.cache.SetBooking(ctx, booking)
	_ = s.cache.DeleteBookingsByUserID(ctx, booking.UserID.UUID())

	return nil
}

// CancelAccountBookings cancels, and refunds if paid, every open booking of an account that is about
// to be deleted: the bookings the user made and the ones on their listings. Open means pending or
// active and not over yet: nothing moves a booking to completed when it ends, so an active one whose
// time has passed was used and is not refunded. The two-hour cancellation cutoff does not apply.
//
// It stops at the first refund that fails. That booking gets its status back, the ones before it stay
// cancelled and refunded, and calling it again carries on from there.
func (s *BookingService) CancelAccountBookings(ctx context.Context, userID uuid.UUID) error {
	bookings, err := s.repo.GetOpenByAccount(ctx, entity.UserID(userID), s.currentTime())
	if err != nil {
		return errs.MapRepoError(err)
	}

	for _, booking := range bookings {
		err = s.changeStatusAndRefund(ctx, booking, entity.BookingStatusCancelled)
		if errors.Is(err, errs.ErrorConcurrentUpdate) {
			// Someone else changed it first. If it is still open, UserRepository.DeleteCascade refuses
			// to delete the account and the caller runs this again.
			continue
		}

		if err != nil {
			return err
		}

		_ = s.cache.InvalidateBooking(ctx, booking.ID.UUID(), booking.UserID.UUID())
	}

	return nil
}

// confirm makes a pending booking active and refunds the overlapping pending bookings that are rejected
// with it.
func (s *BookingService) confirm(ctx context.Context, booking *aggregate.Booking) error {
	rejected, err := s.repo.Confirm(ctx, booking.ID)
	if err != nil {
		return s.changeStatusError(ctx, booking, err)
	}

	booking.Status = entity.BookingStatusActive
	_ = s.cache.SetBooking(ctx, booking)
	_ = s.cache.DeleteBookingsByUserID(ctx, booking.UserID.UUID())

	for _, b := range rejected {
		_ = s.cache.InvalidateBooking(ctx, b.ID.UUID(), b.UserID.UUID())
	}

	s.refundRejected(ctx, rejected)

	return nil
}

// refundRejected refunds the payments of the bookings that a confirm has just rejected; a booking that
// isn't paid needs nothing. The confirm stands whatever happens here, so a failure is only logged: the
// booking stays rejected with a paid payment, which is what RefundJob looks for. The caller going away
// doesn't stop the refunds.
func (s *BookingService) refundRejected(ctx context.Context, rejected []*aggregate.Booking) {
	if s.paymentRefunder == nil || len(rejected) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), rejectedRefundsTimeout)
	defer cancel()

	for _, booking := range rejected {
		// A free booking has nothing to refund.
		if bookingTotalCents(booking) == 0 {
			continue
		}

		if err := s.paymentRefunder.RefundBookingPayment(ctx, booking); err != nil {
			s.l.Error("failed to refund a booking rejected by a confirm; the refund job retries it",
				zap.Error(err), zap.String("booking_id", booking.ID.String()))
		}
	}
}

// changeStatusAndRefund moves a booking from the status it was read with to status `to`, and refunds
// its payment if `to` is a status that refunds. A failed refund puts the status back.
//
// The status changes only if it is still the one read, so two requests racing on one booking can't
// both succeed. That is also why it changes before the refund: refunding first could refund a booking
// that a concurrent request has just confirmed.
func (s *BookingService) changeStatusAndRefund(ctx context.Context, booking *aggregate.Booking, to entity.BookingStatus) error {
	from := booking.Status

	if err := s.repo.ChangeStatus(ctx, booking.ID, from, to); err != nil {
		return s.changeStatusError(ctx, booking, err)
	}

	// A free booking has nothing to refund.
	if !bookingStatusRefundsPayment(to) || s.paymentRefunder == nil || bookingTotalCents(booking) == 0 {
		return nil
	}

	err := s.paymentRefunder.RefundBookingPayment(ctx, booking)
	if err == nil {
		return nil
	}

	// A read during the refund may have cached the new status.
	_ = s.cache.InvalidateBooking(ctx, booking.ID.UUID(), booking.UserID.UUID())

	// Put the status back so the booking doesn't stay cancelled or rejected without a refund,
	// and the request can be retried.
	if rbErr := s.repo.ChangeStatus(ctx, booking.ID, to, from); rbErr != nil {
		// The booking stays cancelled or rejected without a refund: this needs someone to look at it.
		return errs.ErrInternal("failed to restore the booking status after a failed refund", errors.Join(err, rbErr))
	}

	return err
}

// changeStatusError maps a failed ChangeStatus to the error returned to the client.
func (s *BookingService) changeStatusError(ctx context.Context, booking *aggregate.Booking, err error) error {
	// The booking read above (possibly from the cache) may be out of date: another request changed it
	// first, or (unlikely, see BookingRepository.ChangeStatus) Postgres aborted this one to break a
	// deadlock (40P01). Overlapping confirms don't deadlock: the repository serializes them per parking,
	// so the later one sees its booking already rejected and gets ErrBookingStatusChanged. Drop the
	// cached copy so a retry reads it fresh.
	if errors.Is(err, repoerrs.ErrBookingStatusChanged) || errors.Is(err, repoerrs.ErrDeadlockDetected) {
		_ = s.cache.InvalidateBooking(ctx, booking.ID.UUID(), booking.UserID.UUID())
	}

	return errs.MapRepoError(err)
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
