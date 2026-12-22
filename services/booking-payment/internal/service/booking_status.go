package service

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/errs"
)

// bookingCancellationCutoff is how long before its start a booking can still be
// cancelled by its driver. Admins can cancel at any time.
const bookingCancellationCutoff = 2 * time.Hour

// BookingAction is a status change the API offers, POST /v1/bookings/{booking_id}/<action>.
type BookingAction string

// The booking actions.
const (
	BookingActionCancel   BookingAction = "cancel"
	BookingActionConfirm  BookingAction = "confirm"
	BookingActionReject   BookingAction = "reject"
	BookingActionComplete BookingAction = "complete"
)

// bookingTransition is what an action does.
type bookingTransition struct {
	// from lists the statuses the action applies to. From any other status it answers 409.
	from []entity.BookingStatus
	// to is the status the booking gets.
	to entity.BookingStatus
	// actors may take the action besides admins; 0 means admins only.
	actors actor
	// denied is the message for a caller who may not take the action.
	denied string
	// done names the action in "can't be <done>" messages.
	done string
}

// bookingTransitions is the table of allowed status changes. No other change is possible.
func bookingTransitions() map[BookingAction]bookingTransition {
	return map[BookingAction]bookingTransition{
		BookingActionCancel: {
			from:   []entity.BookingStatus{entity.BookingStatusPending, entity.BookingStatusActive},
			to:     entity.BookingStatusCancelled,
			actors: actorDriver,
			denied: "only the driver who booked or an admin can cancel a booking",
			done:   "cancelled",
		},
		BookingActionConfirm: {
			from:   []entity.BookingStatus{entity.BookingStatusPending},
			to:     entity.BookingStatusActive,
			actors: actorOwner,
			denied: "only the listing's owner or an admin can confirm a booking",
			done:   "confirmed",
		},
		BookingActionReject: {
			from:   []entity.BookingStatus{entity.BookingStatusPending},
			to:     entity.BookingStatusRejected,
			actors: actorOwner,
			denied: "only the listing's owner or an admin can reject a booking",
			done:   "rejected",
		},
		BookingActionComplete: {
			from:   []entity.BookingStatus{entity.BookingStatusActive},
			to:     entity.BookingStatusCompleted,
			actors: 0,
			denied: "only an admin can mark a booking as completed",
			done:   "completed",
		},
	}
}

// ChangeBookingStatus takes action on a booking for caller and returns the
// booking with its new status. Who may take each action, and from which
// statuses, is in bookingTransitions; any other change is ErrorStatusChangeNotAllowed.
//
// The status changes only if it is still the one read here (compare-and-set),
// so two requests racing on one booking can't both succeed. A cancelled or
// rejected booking is refunded if it is paid (see callOff).
//
// Confirming a booking rejects the overlapping pending ones, which are refunded
// too. A refund that fails there doesn't undo the confirm: it is logged, and
// RefundJob retries it.
func (s *BookingService) ChangeBookingStatus(
	ctx context.Context, bookingID uuid.UUID, action BookingAction, caller dto.Caller,
) (*dto.BookingInfo, error) {
	transition, ok := bookingTransitions()[action]
	if !ok {
		return nil, errs.ErrValidationFailed("unknown booking action " + string(action))
	}

	// Read fresh, not from the cache: the compare-and-set below needs the current status.
	booking, err := s.repo.GetByID(ctx, entity.BookingID(bookingID))
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	err = s.checkTransition(ctx, booking, caller, action, transition)
	if err != nil {
		return nil, err
	}

	rejected, err := s.changeStatus(ctx, booking, action, transition.to, caller)
	if err != nil {
		// The cached booking may be out of date, or have a status that was undone: drop it so a retry reads it fresh.
		s.cacheFailed(ctx, "invalidate booking", s.cache.InvalidateBooking(ctx, bookingID, booking.UserID.UUID()))

		return nil, err
	}

	booking.Status = transition.to
	booking.UpdatedAt = s.now()

	s.counter.count(ctx, 1, booking.Status)
	s.counter.count(ctx, len(rejected), entity.BookingStatusRejected)

	s.cacheFailed(ctx, "cache booking", s.cache.SetBooking(ctx, booking))
	s.cacheFailed(ctx, "invalidate user bookings", s.cache.DeleteBookingsByUserID(ctx, booking.UserID.UUID()))

	s.invalidate(ctx, rejected)
	s.finishCallOffs(ctx, rejected)

	return s.bookingInfo(ctx, booking, caller.ID), nil
}

// changeStatus takes action, which moves booking to status to. It returns the
// bookings that a confirm rejected. Everything but the refunds of those is done
// when it returns.
func (s *BookingService) changeStatus(
	ctx context.Context, booking *aggregate.Booking, action BookingAction, to entity.BookingStatus, caller dto.Caller,
) ([]*aggregate.Booking, error) {
	switch action {
	case BookingActionCancel, BookingActionReject:
		return nil, s.callOff(ctx, booking, to, callOffReason(booking, action, caller))
	case BookingActionConfirm:
		return s.confirm(ctx, booking)
	case BookingActionComplete:
		if err := s.repo.ChangeStatus(ctx, booking.ID, booking.Status, to); err != nil {
			return nil, errs.MapRepoError(err)
		}
	}

	return nil, nil
}

// confirm makes a pending booking active and publishes it. It returns the
// overlapping pending bookings that are rejected with it.
func (s *BookingService) confirm(ctx context.Context, booking *aggregate.Booking) ([]*aggregate.Booking, error) {
	var rejected []*aggregate.Booking

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error

		// First in the transaction: it takes the lock that keeps two confirms from deadlocking.
		rejected, err = s.repo.Confirm(ctx, booking.ID)
		if err != nil {
			return err
		}

		return s.events.BookingConfirmed(ctx, booking, cancelBefore(booking))
	})
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	return rejected, nil
}

// checkTransition reports whether caller may take action on booking now:
// 403 for a caller the action isn't for, then 409 for a status it doesn't
// apply to, then 400 for a cancel too close to the start.
func (s *BookingService) checkTransition(
	ctx context.Context, booking *aggregate.Booking, caller dto.Caller, action BookingAction, transition bookingTransition,
) error {
	if err := s.checkAccess(ctx, booking, caller, transition.actors, transition.denied); err != nil {
		return err
	}

	if !slices.Contains(transition.from, booking.Status) {
		return errs.ErrStatusChangeNotAllowed("this booking is " + string(booking.Status) + ", so it can't be " + transition.done)
	}

	if action == BookingActionCancel && !caller.Admin && !s.now().Before(cancelBefore(booking)) {
		return errs.ErrValidationFailed("a booking can't be cancelled within two hours of its start time")
	}

	return nil
}

// cancelBefore is the last moment the driver can cancel booking.
func cancelBefore(booking *aggregate.Booking) time.Time {
	return booking.StartTime.Add(-bookingCancellationCutoff)
}
