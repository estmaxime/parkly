package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/estmaxime/parkly/services/shared/logger"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/errs"
	repomocks "github.com/estmaxime/parkly/services/booking-payment/mocks/repository"
)

// confirmFixture is a pending booking about to be confirmed by its listing's
// owner, which rejects two overlapping ones.
type confirmFixture struct {
	bookingFixture

	owner    dto.Caller
	booking  *aggregate.Booking
	rejected []*aggregate.Booking
}

func newConfirmFixture(t *testing.T) confirmFixture {
	t.Helper()

	owner := dto.Caller{ID: uuid.New(), Admin: false}
	booking := testBooking(uuid.New(), entity.BookingStatusPending)
	rejected := []*aggregate.Booking{
		testBooking(uuid.New(), entity.BookingStatusRejected),
		testBooking(uuid.New(), entity.BookingStatusRejected),
	}

	f := newBookingFixtureWith(t, func(cache *repomocks.MockBookingCache) {
		for _, b := range rejected {
			cache.EXPECT().InvalidateBooking(gomock.Any(), b.ID.UUID(), b.UserID.UUID()).Return(nil)
		}
	})
	f.repo.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)
	f.parkingOperation.EXPECT().GetParking(gomock.Any(), booking.ParkingID.UUID()).Return(testParking(owner.ID, dto.ParkingRate{}), nil)

	return confirmFixture{bookingFixture: f, owner: owner, booking: booking, rejected: rejected}
}

func (f confirmFixture) confirm(ctx context.Context) (*dto.BookingInfo, error) {
	return f.svc.ChangeBookingStatus(ctx, f.booking.ID.UUID(), service.BookingActionConfirm, f.owner)
}

// TestConfirm_RefundsRejectedBookings is the bug this guards against: the
// confirm trigger rejected paid bookings and nobody refunded them.
func TestConfirm_RefundsRejectedBookings(t *testing.T) {
	t.Parallel()

	t.Run("each rejected booking is refunded and published once, after the confirm, and evicted from the cache", func(t *testing.T) {
		t.Parallel()

		f := newConfirmFixture(t)
		// The first one was paid.
		price := f.rejected[0].Price
		gomock.InOrder(
			f.repo.EXPECT().Confirm(inTx(), f.booking.ID).Return(f.rejected, nil),
			f.events.EXPECT().BookingConfirmed(inTx(), f.booking, gomock.Any()).Return(nil),
			f.refunder.EXPECT().RefundBookingPayment(notInTx(), f.rejected[0]).Return(true, nil),
			f.repo.EXPECT().FinishCallOff(inTx(), f.rejected[0].ID).Return(true, nil),
			f.events.EXPECT().BookingCalledOff(inTx(), f.rejected[0], &price).Return(nil),
			f.refunder.EXPECT().RefundBookingPayment(notInTx(), f.rejected[1]).Return(false, nil),
			f.repo.EXPECT().FinishCallOff(inTx(), f.rejected[1].ID).Return(true, nil),
			f.events.EXPECT().BookingCalledOff(inTx(), f.rejected[1], nil).Return(nil),
		)

		if _, err := f.confirm(t.Context()); err != nil {
			t.Fatalf("confirm: %v", err)
		}
	})

	t.Run("a failed refund is logged, and stops neither the confirm nor the other refunds", func(t *testing.T) {
		t.Parallel()

		f := newConfirmFixture(t)
		f.repo.EXPECT().Confirm(gomock.Any(), f.booking.ID).Return(f.rejected, nil)
		f.events.EXPECT().BookingConfirmed(gomock.Any(), f.booking, gomock.Any()).Return(nil)
		// Nobody is told about the first one before its money is back.
		f.refunder.EXPECT().RefundBookingPayment(gomock.Any(), f.rejected[0]).
			Return(false, errs.ErrInternal("failed to refund payment", errTestDB))
		f.expectFinished(f.rejected[1], false, nil)

		core, logs := observer.New(zap.ErrorLevel)

		info, err := f.confirm(logger.WithCtx(t.Context(), zap.New(core)))
		if err != nil || info.Booking.Status != entity.BookingStatusActive {
			t.Fatalf("the confirm must stand, got (%+v, %v)", info, err)
		}

		entries := logs.All()
		if len(entries) != 1 || entries[0].ContextMap()["booking_id"] != f.rejected[0].ID.String() {
			t.Fatalf("expected one error for booking %s, got %+v", f.rejected[0].ID, entries)
		}
	})

	t.Run("the refunds go on when the caller goes away after the confirm", func(t *testing.T) {
		t.Parallel()

		f := newConfirmFixture(t)

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		f.repo.EXPECT().Confirm(gomock.Any(), f.booking.ID).
			DoAndReturn(func(context.Context, entity.BookingID) ([]*aggregate.Booking, error) {
				cancel()

				return f.rejected, nil
			})
		f.events.EXPECT().BookingConfirmed(gomock.Any(), f.booking, gomock.Any()).Return(nil)
		f.refunder.EXPECT().RefundBookingPayment(gomock.Any(), gomock.Any()).
			DoAndReturn(func(ctx context.Context, _ *aggregate.Booking) (bool, error) {
				if _, bounded := ctx.Deadline(); !bounded {
					t.Error("the refunds must have a deadline")
				}

				return false, ctx.Err()
			}).Times(len(f.rejected))
		f.repo.EXPECT().FinishCallOff(gomock.Any(), gomock.Any()).Return(true, nil).Times(len(f.rejected))
		f.events.EXPECT().BookingCalledOff(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).Times(len(f.rejected))

		core, logs := observer.New(zap.ErrorLevel)

		if _, err := f.confirm(logger.WithCtx(ctx, zap.New(core))); err != nil || logs.Len() != 0 {
			t.Fatalf("confirm = %v, logged %+v", err, logs.All())
		}
	})
}
