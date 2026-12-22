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

// A booking is called off, which means cancelled or rejected, in three steps:
//
//  1. its status changes, and its event is marked as pending;
//  2. its payment is refunded, if it is paid;
//  3. the event is published, and no longer pending.
//
// So nobody is told about a refund that didn't happen, and a crash loses nothing:
// RefundJob takes steps 2 and 3 for the bookings where they are still missing.

// callOffsTimeout is how long a confirm, or a deleted account or listing, spends on
// finishing the bookings called off with it. It fits into the HTTP server's 15-second
// write timeout and the 15 seconds a Kafka event has; what isn't done by then is left
// to RefundJob.
const callOffsTimeout = 8 * time.Second

// callOff cancels or rejects booking (to) at a caller's request. If the refund
// fails, the status is put back, so the booking doesn't stay called off without a
// refund, and the request can be retried.
//
// The status changes only if it is still the one booking was read with
// (compare-and-set), and before the refund: refunding first could refund a booking
// that a concurrent request has just confirmed.
func (s *BookingService) callOff(
	ctx context.Context, booking *aggregate.Booking, to entity.BookingStatus, reason entity.CallOffReason,
) error {
	previous := booking.Status

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		// Rejected bookings still count.
		if err := s.repo.CallOff(ctx, booking.ID, previous, to, reason); err != nil || to != entity.BookingStatusCancelled {
			return err
		}

		return s.publishCount(ctx, booking.ParkingID)
	})
	if err != nil {
		return errs.MapRepoError(err)
	}

	booking.Status, booking.CalledOffReason = to, reason

	refunded, err := s.refunder.RefundBookingPayment(ctx, booking)
	if err != nil {
		return s.undoCallOff(ctx, booking, previous, err)
	}

	if err = s.publishCallOff(ctx, booking, refunded); err != nil {
		// The booking is called off and refunded, which is what the caller asked for.
		logCallOffLeft(ctx, booking, err)
	}

	return nil
}

// undoCallOff puts the status of booking back after its refund failed with refundErr,
// and returns the error for the caller. Nobody was told that it was called off.
func (s *BookingService) undoCallOff(
	ctx context.Context, booking *aggregate.Booking, previous entity.BookingStatus, refundErr error,
) error {
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		err := s.repo.UndoCallOff(ctx, booking.ID, booking.Status, previous)
		if err != nil || booking.Status != entity.BookingStatusCancelled {
			return err
		}

		return s.publishCount(ctx, booking.ParkingID)
	})
	if err != nil {
		// The booking stays called off, and RefundJob refunds it.
		return errs.ErrInternal("failed to restore the booking status after a failed refund", errors.Join(refundErr, err))
	}

	booking.Status, booking.CalledOffReason = previous, ""

	return errs.EnsureAppError("failed to refund the booking's payment", refundErr)
}

// FinishCallOff refunds a booking that is called off, if it is paid, and publishes
// that it is called off, unless that is published already. Doing it again is safe.
func (s *BookingService) FinishCallOff(ctx context.Context, booking *aggregate.Booking) error {
	refunded, err := s.refunder.RefundBookingPayment(ctx, booking)
	if err != nil {
		return errs.EnsureAppError("failed to refund the booking's payment", err)
	}

	return s.publishCallOff(ctx, booking, refunded)
}

// publishCallOff publishes that booking is called off, once.
func (s *BookingService) publishCallOff(ctx context.Context, booking *aggregate.Booking, refunded bool) error {
	var refund *entity.Money
	if refunded {
		refund = &booking.Price
	}

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		pending, err := s.repo.FinishCallOff(ctx, booking.ID)
		if err != nil || !pending {
			return err
		}

		return s.events.BookingCalledOff(ctx, booking, refund)
	})
	if err != nil {
		return errs.MapRepoError(err)
	}

	return nil
}

// finishCallOffs is FinishCallOff for the bookings called off with a confirm or a
// deletion. Those stand whatever happens here, so a failure is only logged. The
// caller going away doesn't stop it.
func (s *BookingService) finishCallOffs(ctx context.Context, bookings []*aggregate.Booking) {
	if len(bookings) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), callOffsTimeout)
	defer cancel()

	for i, booking := range bookings {
		if ctx.Err() != nil {
			if l, ok := logger.FromCtx(ctx); ok {
				l.Warn("out of time to finish called-off bookings; the refund job does it", zap.Int("left", len(bookings)-i))
			}

			return
		}

		if err := s.FinishCallOff(ctx, booking); err != nil {
			logCallOffLeft(ctx, booking, err)
		}
	}
}

// CancelAccountBookings cancels the open bookings of a deleted account, the ones the
// user made and the ones on their listings, and refunds them. The user's own bookings
// are then deleted; the other drivers keep theirs as cancelled. Open means not over
// yet: a booking that is over was used. The two-hour rule doesn't apply.
//
// It fails only while nothing is cancelled yet. A refund that fails is left to RefundJob.
func (s *BookingService) CancelAccountBookings(ctx context.Context, userID uuid.UUID) error {
	var cancelled, deleted []*aggregate.Booking

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error

		cancelled, err = s.repo.CancelOpenByAccount(ctx, entity.UserID(userID), entity.CallOffAccountDeleted, s.now())
		if err != nil {
			return err
		}

		deleted, err = s.repo.DeleteByUser(ctx, entity.UserID(userID))
		if err != nil {
			return err
		}

		return s.publishCount(ctx, parkingsOf(cancelled, deleted)...)
	})
	if err != nil {
		return errs.MapRepoError(err)
	}

	s.counter.count(ctx, len(cancelled), entity.BookingStatusCancelled)

	s.invalidate(ctx, cancelled)
	s.invalidate(ctx, deleted)
	s.finishCallOffs(ctx, cancelled)

	return nil
}

// CancelListingBookings cancels the open bookings of a deleted listing and refunds
// them, like CancelAccountBookings.
func (s *BookingService) CancelListingBookings(ctx context.Context, parkingID uuid.UUID, reason entity.CallOffReason) error {
	// One statement, and no new booking count: nobody shows the listing any more.
	cancelled, err := s.repo.CancelOpenByParking(ctx, entity.ParkingID(parkingID), reason, s.now())
	if err != nil {
		return errs.MapRepoError(err)
	}

	s.counter.count(ctx, len(cancelled), entity.BookingStatusCancelled)

	s.invalidate(ctx, cancelled)
	s.finishCallOffs(ctx, cancelled)

	return nil
}

// invalidate drops bookings from the cache.
func (s *BookingService) invalidate(ctx context.Context, bookings []*aggregate.Booking) {
	for _, booking := range bookings {
		s.cacheFailed(ctx, "invalidate booking", s.cache.InvalidateBooking(ctx, booking.ID.UUID(), booking.UserID.UUID()))
	}
}

// publishCount publishes how many bookings each listing has now. Call it after the
// change, in its transaction.
func (s *BookingService) publishCount(ctx context.Context, parkingIDs ...entity.ParkingID) error {
	for _, parkingID := range parkingIDs {
		total, err := s.repo.CountByParking(ctx, parkingID)
		if err != nil {
			return err //nolint:wrapcheck // the caller maps repository errors
		}

		if err := s.events.BookingCountChanged(ctx, parkingID.UUID(), total); err != nil {
			return err //nolint:wrapcheck // the caller maps it
		}
	}

	return nil
}

// parkingsOf returns the listings of the bookings, each once.
func parkingsOf(lists ...[]*aggregate.Booking) []entity.ParkingID {
	seen := make(map[entity.ParkingID]struct{})
	parkings := make([]entity.ParkingID, 0)

	for _, bookings := range lists {
		for _, booking := range bookings {
			if _, ok := seen[booking.ParkingID]; !ok {
				seen[booking.ParkingID] = struct{}{}
				parkings = append(parkings, booking.ParkingID)
			}
		}
	}

	return parkings
}

// callOffReason tells who calls booking off with action.
func callOffReason(booking *aggregate.Booking, action BookingAction, caller dto.Caller) entity.CallOffReason {
	switch {
	case action == BookingActionCancel && caller.ID == booking.UserID.UUID():
		return entity.CallOffByDriver
	case action == BookingActionReject && caller.ID == booking.OwnerID.UUID():
		return entity.CallOffByOwner
	default:
		return entity.CallOffByAdmin
	}
}

func logCallOffLeft(ctx context.Context, booking *aggregate.Booking, err error) {
	if l, ok := logger.FromCtx(ctx); ok {
		l.Error("failed to finish a called-off booking; the refund job retries it",
			zap.Error(err), zap.String("booking_id", booking.ID.String()))
	}
}
