// Package service holds the booking-payment service's use cases: bookings,
// their payments and refunds, Stripe webhooks, and the end-of-booking reminder.
package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/logger"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/errs"
)

// bookingListCacheLimit is the page size whose first page of a user's bookings
// is cached: the API's default limit, the one the app uses.
const bookingListCacheLimit = 20

// BookingRepository stores bookings.
type BookingRepository interface {
	BookingStatusRepository

	// Create stores a new booking. It returns ErrBookingSlotTaken when an active
	// booking of the listing overlaps it.
	Create(ctx context.Context, booking *aggregate.Booking) (uuid.UUID, error)
	GetByID(ctx context.Context, bookingID entity.BookingID) (*aggregate.Booking, error)
	GetByUserID(ctx context.Context, userID entity.UserID, page dto.Page) ([]*aggregate.Booking, error)
	GetByParkingID(ctx context.Context, parkingID entity.ParkingID, page dto.Page) ([]*aggregate.Booking, error)
	GetAll(ctx context.Context, filter dto.BookingFilter, page dto.Page) ([]*aggregate.Booking, error)
	// CountByParking counts a listing's bookings, cancelled and deleted ones left out.
	CountByParking(ctx context.Context, parkingID entity.ParkingID) (int, error)
	// DeleteUnpaid deletes a booking that has no paid payment, and returns
	// ErrBookingPaid for one that has.
	DeleteUnpaid(ctx context.Context, bookingID entity.BookingID) error
}

// BookingStatusRepository changes the status of bookings. A change from a status
// that the booking no longer has is ErrBookingStatusChanged.
type BookingStatusRepository interface {
	// ChangeStatus moves a booking from status `from` to `to`. The methods below
	// confirm, cancel and reject one.
	ChangeStatus(ctx context.Context, bookingID entity.BookingID, from, to entity.BookingStatus) error
	// Confirm moves a booking from pending to active and returns the overlapping
	// pending bookings of the listing, which are rejected with it.
	// ErrBookingSlotTaken means another active booking of the listing holds the
	// slot. In a transaction it must come first.
	Confirm(ctx context.Context, bookingID entity.BookingID) ([]*aggregate.Booking, error)
	// CallOff cancels or rejects a booking and marks its event as pending.
	CallOff(ctx context.Context, bookingID entity.BookingID, from, to entity.BookingStatus, reason entity.CallOffReason) error
	// UndoCallOff gives a called-off booking whose event is still pending its previous status back.
	UndoCallOff(ctx context.Context, bookingID entity.BookingID, calledOff, previous entity.BookingStatus) error
	// FinishCallOff marks the event of a called-off booking as published, and reports whether it was pending.
	FinishCallOff(ctx context.Context, bookingID entity.BookingID) (bool, error)
	// CancelOpenByAccount cancels the bookings, made by the user or on their
	// listings, that aren't over at now. Their events are pending. It returns them.
	CancelOpenByAccount(
		ctx context.Context, userID entity.UserID, reason entity.CallOffReason, now time.Time,
	) ([]*aggregate.Booking, error)
	// CancelOpenByParking is CancelOpenByAccount for the bookings of a listing.
	CancelOpenByParking(
		ctx context.Context, parkingID entity.ParkingID, reason entity.CallOffReason, now time.Time,
	) ([]*aggregate.Booking, error)
	// DeleteByUser deletes every booking the user made, and returns them.
	DeleteByUser(ctx context.Context, userID entity.UserID) ([]*aggregate.Booking, error)
}

// BookingCache caches bookings and the first page of each user's bookings.
type BookingCache interface {
	GetBookingByID(ctx context.Context, id uuid.UUID) (*aggregate.Booking, error)
	SetBooking(ctx context.Context, booking *aggregate.Booking) error
	GetBookingsByUserID(ctx context.Context, userID uuid.UUID) ([]*aggregate.Booking, error)
	SetBookingsByUserID(ctx context.Context, userID uuid.UUID, bookings []*aggregate.Booking) error
	DeleteBookingsByUserID(ctx context.Context, userID uuid.UUID) error
	InvalidateBooking(ctx context.Context, bookingID, userID uuid.UUID) error
}

// ParkingOperationService is the parking-operation service, which owns
// listings. Its errors are *errs.AppError: ErrorParkingNotFound for a listing
// that doesn't exist, and ErrorDependencyUnavailable while parking-operation
// can't be reached.
type ParkingOperationService interface {
	GetParking(ctx context.Context, parkingID uuid.UUID) (*dto.Parking, error)
}

// BookingPaymentRefunder refunds the payment of a booking that is called off, at
// most once however often it is asked. It reports whether the booking was paid, so
// the money went back now or earlier, and fails when it can't tell which payment to refund.
type BookingPaymentRefunder interface {
	RefundBookingPayment(ctx context.Context, booking *aggregate.Booking) (bool, error)
}

// BookingService books listings and runs the bookings' lifecycle.
type BookingService struct {
	tx               Transactor
	events           EventPublisher
	repo             BookingRepository
	cache            BookingCache
	parkingOperation ParkingOperationService
	refunder         BookingPaymentRefunder
	counter          bookingCounter
	now              func() time.Time
}

// NewBookingService returns a BookingService.
func NewBookingService(
	tx Transactor,
	events EventPublisher,
	repo BookingRepository,
	cache BookingCache,
	parkingOperation ParkingOperationService,
	refunder BookingPaymentRefunder,
) *BookingService {
	return &BookingService{
		tx:               tx,
		events:           events,
		repo:             repo,
		cache:            cache,
		parkingOperation: parkingOperation,
		refunder:         refunder,
		counter:          newBookingCounter(),
		now:              time.Now,
	}
}

// CreateBooking books the listing parkingID for userID during [startTime, endTime).
// The price is computed here from the listing's rates (see bookingPrice), never
// taken from the client, and the listing's title, address and coordinates are
// copied onto the booking. The listing comes from parking-operation, so this
// fails with ErrorDependencyUnavailable while that can't be reached.
func (s *BookingService) CreateBooking(
	ctx context.Context, userID, parkingID uuid.UUID, startTime, endTime time.Time,
) (*dto.BookingInfo, error) {
	if !endTime.After(startTime) {
		return nil, errs.ErrValidationFailed("end_time must be after start_time")
	}

	parking, err := s.parkingOperation.GetParking(ctx, parkingID)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	price, err := bookingPrice(parking.Rate, startTime, endTime)
	if err != nil {
		return nil, err
	}

	if parking.Location == nil {
		return nil, errs.ErrValidationFailed("the listing has no location yet, so it can't be booked")
	}

	snapshot := entity.ParkingSnapshot{
		Title:     parking.Title,
		Address:   parking.Location.Address,
		Latitude:  parking.Location.Latitude,
		Longitude: parking.Location.Longitude,
	}

	booking, err := aggregate.NewBooking(entity.ParkingID(parkingID), entity.UserID(userID), entity.UserID(parking.OwnerID),
		startTime, endTime, price, snapshot)
	if err != nil {
		return nil, errs.NewAppError("invalid booking", errs.ErrorValidationFailed, err)
	}

	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		id, createErr := s.repo.Create(ctx, booking)
		if createErr != nil {
			return createErr
		}

		booking.ID = entity.BookingID(id)

		return s.publishCount(ctx, booking.ParkingID)
	})
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	s.counter.count(ctx, 1, booking.Status)

	s.cacheFailed(ctx, "cache booking", s.cache.SetBooking(ctx, booking))
	s.cacheFailed(ctx, "invalidate user bookings", s.cache.DeleteBookingsByUserID(ctx, userID))

	// A new booking is pending, so it never carries the entry code.
	return &dto.BookingInfo{Booking: booking, EntryCode: nil}, nil
}

// GetBooking returns a booking to its driver, the listing's owner or an admin.
// Telling whether the caller owns the listing needs parking-operation, so for
// anyone else it fails with ErrorDependencyUnavailable while that can't be reached.
func (s *BookingService) GetBooking(ctx context.Context, bookingID uuid.UUID, caller dto.Caller) (*dto.BookingInfo, error) {
	booking, err := s.cachedBooking(ctx, bookingID)
	if err != nil {
		return nil, err
	}

	err = s.checkAccess(ctx, booking, caller, actorDriver|actorOwner,
		"only the driver who booked, the listing's owner or an admin can read this booking")
	if err != nil {
		return nil, err
	}

	return s.bookingInfo(ctx, booking, caller.ID), nil
}

// ListMyBookings lists userID's own bookings, by start time, newest first.
func (s *BookingService) ListMyBookings(ctx context.Context, userID uuid.UUID, page dto.Page) ([]*dto.BookingInfo, error) {
	cacheable := page.Offset == 0 && page.Limit == bookingListCacheLimit
	if cacheable {
		if cached, err := s.cache.GetBookingsByUserID(ctx, userID); err == nil {
			return s.bookingInfos(ctx, cached, userID), nil
		}
	}

	bookings, err := s.repo.GetByUserID(ctx, entity.UserID(userID), page)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	if cacheable {
		s.cacheFailed(ctx, "cache user bookings", s.cache.SetBookingsByUserID(ctx, userID, bookings))
	}

	return s.bookingInfos(ctx, bookings, userID), nil
}

// ListParkingBookings lists the bookings of a listing for its owner or an
// admin. For anyone but an admin it needs parking-operation to tell the owner.
func (s *BookingService) ListParkingBookings(
	ctx context.Context, parkingID uuid.UUID, caller dto.Caller, page dto.Page,
) ([]*dto.BookingInfo, error) {
	if !caller.Admin {
		parking, err := s.parkingOperation.GetParking(ctx, parkingID)
		if err != nil {
			return nil, errs.MapRepoError(err)
		}

		if parking.OwnerID != caller.ID {
			return nil, errs.ErrNotOwner("only the listing's owner or an admin can list its bookings")
		}
	}

	bookings, err := s.repo.GetByParkingID(ctx, entity.ParkingID(parkingID), page)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	return withoutEntryCodes(bookings), nil
}

// ListAllBookings lists bookings for the admin view, which never carries entry codes.
func (s *BookingService) ListAllBookings(
	ctx context.Context, filter dto.BookingFilter, page dto.Page,
) ([]*dto.BookingInfo, error) {
	bookings, err := s.repo.GetAll(ctx, filter, page)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	return withoutEntryCodes(bookings), nil
}

// DeleteBooking deletes a booking that isn't paid, for its driver or an admin.
// A paid booking is cancelled instead, so its payment is refunded.
func (s *BookingService) DeleteBooking(ctx context.Context, bookingID uuid.UUID, caller dto.Caller) error {
	booking, err := s.repo.GetByID(ctx, entity.BookingID(bookingID))
	if err != nil {
		return errs.MapRepoError(err)
	}

	err = s.checkAccess(ctx, booking, caller, actorDriver, "only the driver who booked or an admin can delete a booking")
	if err != nil {
		return err
	}

	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if deleteErr := s.repo.DeleteUnpaid(ctx, booking.ID); deleteErr != nil {
			return deleteErr
		}

		return s.publishCount(ctx, booking.ParkingID)
	})
	if err != nil {
		return errs.MapRepoError(err)
	}

	s.cacheFailed(ctx, "invalidate booking", s.cache.InvalidateBooking(ctx, bookingID, booking.UserID.UUID()))

	return nil
}

// cachedBooking returns a booking from the cache, or from the repository on a miss.
func (s *BookingService) cachedBooking(ctx context.Context, bookingID uuid.UUID) (*aggregate.Booking, error) {
	if cached, err := s.cache.GetBookingByID(ctx, bookingID); err == nil {
		return cached, nil
	}

	booking, err := s.repo.GetByID(ctx, entity.BookingID(bookingID))
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	s.cacheFailed(ctx, "cache booking", s.cache.SetBooking(ctx, booking))

	return booking, nil
}

// actor is a part a caller plays for a booking. Admins may do anything.
type actor int

const (
	// actorDriver is the user who made the booking.
	actorDriver actor = 1 << iota
	// actorOwner is the owner of the booked listing.
	actorOwner
)

// checkAccess returns nil when caller is an admin or plays one of the parts in
// allowed, and an ErrNotOwner with denied otherwise. Telling the listing's owner
// needs parking-operation, so it fails with ErrorDependencyUnavailable while
// that can't be reached. A listing that no longer exists has no owner.
func (s *BookingService) checkAccess(
	ctx context.Context, booking *aggregate.Booking, caller dto.Caller, allowed actor, denied string,
) error {
	if caller.Admin {
		return nil
	}

	if allowed&actorDriver != 0 && booking.UserID.UUID() == caller.ID {
		return nil
	}

	if allowed&actorOwner != 0 {
		parking, err := s.parkingOperation.GetParking(ctx, booking.ParkingID.UUID())

		switch {
		case errors.Is(err, errs.ErrorParkingNotFound):
		case err != nil:
			return errs.MapRepoError(err)
		case parking.OwnerID == caller.ID:
			return nil
		}
	}

	return errs.ErrNotOwner(denied)
}

// bookingInfo returns booking as callerID gets it: with the listing's entry
// code only for its driver while it is active (see entryCode).
func (s *BookingService) bookingInfo(ctx context.Context, booking *aggregate.Booking, callerID uuid.UUID) *dto.BookingInfo {
	return &dto.BookingInfo{Booking: booking, EntryCode: s.entryCode(ctx, booking, callerID, nil)}
}

// bookingInfos is bookingInfo for a list. Each listing is read at most once.
func (s *BookingService) bookingInfos(ctx context.Context, bookings []*aggregate.Booking, callerID uuid.UUID) []*dto.BookingInfo {
	codes := make(map[entity.ParkingID]*string)
	infos := make([]*dto.BookingInfo, 0, len(bookings))

	for _, booking := range bookings {
		infos = append(infos, &dto.BookingInfo{Booking: booking, EntryCode: s.entryCode(ctx, booking, callerID, codes)})
	}

	return infos
}

// entryCode returns the listing's entry code when callerID is the driver of
// booking and booking is active, and nil otherwise. It is read from
// parking-operation when the booking is fetched; when that fails, the booking
// is still returned, without the code. codes, when not nil, keeps the codes
// already read.
func (s *BookingService) entryCode(
	ctx context.Context, booking *aggregate.Booking, callerID uuid.UUID, codes map[entity.ParkingID]*string,
) *string {
	if booking.Status != entity.BookingStatusActive || booking.UserID.UUID() != callerID {
		return nil
	}

	if code, ok := codes[booking.ParkingID]; ok {
		return code
	}

	var code *string
	if parking, err := s.parkingOperation.GetParking(ctx, booking.ParkingID.UUID()); err == nil {
		code = parking.EntryCode
	}

	if codes != nil {
		codes[booking.ParkingID] = code
	}

	return code
}

// withoutEntryCodes returns bookings as the owner and admin lists show them.
func withoutEntryCodes(bookings []*aggregate.Booking) []*dto.BookingInfo {
	infos := make([]*dto.BookingInfo, 0, len(bookings))
	for _, booking := range bookings {
		infos = append(infos, &dto.BookingInfo{Booking: booking, EntryCode: nil})
	}

	return infos
}

// cacheFailed logs a failed cache write. The cache is best effort: Postgres
// already holds the change, and every cached entry expires.
func (*BookingService) cacheFailed(ctx context.Context, what string, err error) {
	if err == nil {
		return
	}

	if l, ok := logger.FromCtx(ctx); ok {
		l.Warn("booking cache: failed to "+what, zap.Error(err))
	}
}
