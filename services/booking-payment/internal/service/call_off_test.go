package service_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/estmaxime/parkly/services/shared/logger"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/payment"
	repoerrs "github.com/estmaxime/parkly/services/booking-payment/internal/repository/errs"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/errs"
)

var errRefund = errs.ErrInternal("failed to refund payment", errTestDB)

// cancelledByDriver is an active booking that its driver cancels.
func cancelledByDriver(f bookingFixture) (*aggregate.Booking, dto.Caller) {
	driver := dto.Caller{ID: uuid.New(), Admin: false}
	booking := testBooking(driver.ID, entity.BookingStatusActive)
	f.repo.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)

	return booking, driver
}

func (f bookingFixture) cancel(t *testing.T, booking *aggregate.Booking, caller dto.Caller) (*dto.BookingInfo, error) {
	t.Helper()

	return f.svc.ChangeBookingStatus(t.Context(), booking.ID.UUID(), service.BookingActionCancel, caller)
}

func TestCallOff_ByRequest(t *testing.T) {
	t.Parallel()

	t.Run("a paid booking: the status changes, then the refund, then the event with the amount", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		booking, driver := cancelledByDriver(f)
		price := booking.Price

		gomock.InOrder(
			f.repo.EXPECT().CallOff(inTx(), booking.ID, entity.BookingStatusActive, entity.BookingStatusCancelled, entity.CallOffByDriver).
				Return(nil),
			f.repo.EXPECT().CountByParking(inTx(), booking.ParkingID).Return(3, nil),
			f.events.EXPECT().BookingCountChanged(inTx(), booking.ParkingID.UUID(), 3).Return(nil),
			f.refunder.EXPECT().RefundBookingPayment(notInTx(), booking).Return(true, nil),
			f.repo.EXPECT().FinishCallOff(inTx(), booking.ID).Return(true, nil),
			f.events.EXPECT().BookingCalledOff(inTx(), booking, &price).
				DoAndReturn(func(_ context.Context, b *aggregate.Booking, _ *entity.Money) error {
					if b.Status != entity.BookingStatusCancelled || b.CalledOffReason != entity.CallOffByDriver {
						t.Errorf("published status %s and reason %s", b.Status, b.CalledOffReason)
					}

					return nil
				}),
		)

		info, err := f.cancel(t, booking, driver)
		if err != nil || info.Booking.Status != entity.BookingStatusCancelled {
			t.Fatalf("unexpected result (%+v, %v)", info, err)
		}
	})

	t.Run("a failed refund puts the status and the count back, publishes nothing and fails the request", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		booking, driver := cancelledByDriver(f)

		gomock.InOrder(
			f.repo.EXPECT().CallOff(inTx(), booking.ID, entity.BookingStatusActive, entity.BookingStatusCancelled, entity.CallOffByDriver).
				Return(nil),
			f.repo.EXPECT().CountByParking(inTx(), booking.ParkingID).Return(3, nil),
			f.events.EXPECT().BookingCountChanged(inTx(), booking.ParkingID.UUID(), 3).Return(nil),
			f.refunder.EXPECT().RefundBookingPayment(notInTx(), booking).Return(false, errRefund),
			f.repo.EXPECT().UndoCallOff(inTx(), booking.ID, entity.BookingStatusCancelled, entity.BookingStatusActive).Return(nil),
			f.repo.EXPECT().CountByParking(inTx(), booking.ParkingID).Return(4, nil),
			f.events.EXPECT().BookingCountChanged(inTx(), booking.ParkingID.UUID(), 4).Return(nil),
		)

		_, err := f.cancel(t, booking, driver)
		expectErr(t, err, errs.ErrorInternal)

		if booking.Status != entity.BookingStatusActive || booking.CalledOffReason != "" {
			t.Fatalf("the booking must stay active, got %s (%s)", booking.Status, booking.CalledOffReason)
		}
	})

	t.Run("a refund that fails and can't be undone is an internal error, and left to the job", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		booking, driver := cancelledByDriver(f)

		f.expectCallOff(booking, entity.BookingStatusActive, entity.BookingStatusCancelled, entity.CallOffByDriver)
		f.refunder.EXPECT().RefundBookingPayment(gomock.Any(), booking).
			Return(false, errs.ErrDependencyUnavailable("stripe is down", errTestDB))
		f.repo.EXPECT().UndoCallOff(gomock.Any(), booking.ID, entity.BookingStatusCancelled, entity.BookingStatusActive).
			Return(repoerrs.ErrBookingSlotTaken)

		_, err := f.cancel(t, booking, driver)
		expectErr(t, err, errs.ErrorInternal)
	})

	t.Run("an event that can't be saved after the refund doesn't fail the request", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		booking, driver := cancelledByDriver(f)

		f.expectCallOff(booking, entity.BookingStatusActive, entity.BookingStatusCancelled, entity.CallOffByDriver)
		f.refunder.EXPECT().RefundBookingPayment(gomock.Any(), booking).Return(true, nil)
		f.repo.EXPECT().FinishCallOff(inTx(), booking.ID).Return(false, errTestDB)

		info, err := f.cancel(t, booking, driver)
		if err != nil || info.Booking.Status != entity.BookingStatusCancelled {
			t.Fatalf("unexpected result (%+v, %v)", info, err)
		}
	})

	t.Run("nothing is refunded when another request changed the booking first", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		booking, driver := cancelledByDriver(f)
		f.repo.EXPECT().CallOff(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(repoerrs.ErrBookingStatusChanged)

		_, err := f.cancel(t, booking, driver)
		expectErr(t, err, errs.ErrorConcurrentUpdate)
	})
}

func TestCancelAccountBookings(t *testing.T) {
	t.Parallel()

	userID := uuid.New()

	t.Run("cancels, deletes and counts in one transaction, then refunds and publishes each", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		own := testBooking(userID, entity.BookingStatusCancelled)
		onListing := testBooking(uuid.New(), entity.BookingStatusCancelled)
		past := testBooking(userID, entity.BookingStatusCompleted)
		past.ParkingID = own.ParkingID // counted once
		price := onListing.Price

		gomock.InOrder(
			f.repo.EXPECT().CancelOpenByAccount(inTx(), entity.UserID(userID), entity.CallOffAccountDeleted, gomock.Any()).
				Return([]*aggregate.Booking{own, onListing}, nil),
			f.repo.EXPECT().DeleteByUser(inTx(), entity.UserID(userID)).Return([]*aggregate.Booking{own, past}, nil),
			f.repo.EXPECT().CountByParking(inTx(), own.ParkingID).Return(0, nil),
			f.events.EXPECT().BookingCountChanged(inTx(), own.ParkingID.UUID(), 0).Return(nil),
			f.repo.EXPECT().CountByParking(inTx(), onListing.ParkingID).Return(2, nil),
			f.events.EXPECT().BookingCountChanged(inTx(), onListing.ParkingID.UUID(), 2).Return(nil),
			// A failed refund doesn't hold up the others, nor the event: the job retries it.
			f.refunder.EXPECT().RefundBookingPayment(notInTx(), own).Return(false, errRefund),
			f.refunder.EXPECT().RefundBookingPayment(notInTx(), onListing).Return(true, nil),
			f.repo.EXPECT().FinishCallOff(inTx(), onListing.ID).Return(true, nil),
			f.events.EXPECT().BookingCalledOff(inTx(), onListing, &price).Return(nil),
		)

		if err := f.svc.CancelAccountBookings(t.Context(), userID); err != nil {
			t.Errorf("CancelAccountBookings: %v", err)
		}
	})

	t.Run("fails when nothing could be cancelled, so the event is tried again", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		f.repo.EXPECT().CancelOpenByAccount(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, repoerrs.ErrDeadlockDetected)
		expectErr(t, f.svc.CancelAccountBookings(t.Context(), userID), errs.ErrorConcurrentUpdate)

		f.repo.EXPECT().CancelOpenByAccount(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		f.repo.EXPECT().DeleteByUser(gomock.Any(), gomock.Any()).Return(nil, errTestDB)
		expectErr(t, f.svc.CancelAccountBookings(t.Context(), userID), errs.ErrorInternal)
	})
}

func TestCancelListingBookings(t *testing.T) {
	t.Parallel()

	t.Run("refunds and publishes each", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		booking := testBooking(uuid.New(), entity.BookingStatusCancelled)
		price := booking.Price

		f.repo.EXPECT().CancelOpenByParking(gomock.Any(), booking.ParkingID, entity.CallOffListingDeleted, gomock.Any()).
			Return([]*aggregate.Booking{booking}, nil)
		f.expectFinished(booking, true, &price)

		if err := f.svc.CancelListingBookings(t.Context(), booking.ParkingID.UUID(), entity.CallOffListingDeleted); err != nil {
			t.Errorf("CancelListingBookings: %v", err)
		}
	})

	t.Run("a database error is returned", func(t *testing.T) {
		t.Parallel()

		f := newBookingFixture(t)
		f.repo.EXPECT().CancelOpenByParking(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errTestDB)
		expectErr(t, f.svc.CancelListingBookings(t.Context(), uuid.New(), entity.CallOffListingDeleted), errs.ErrorInternal)
	})
}

// A Kafka event has 15 seconds, so many slow refunds must not take longer.
func TestCallOffs_LeaveTheRestToTheJobWhenOutOfTime(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		f := newBookingFixture(t)
		bookings := make([]*aggregate.Booking, 10)

		for i := range bookings {
			bookings[i] = testBooking(uuid.New(), entity.BookingStatusCancelled)
		}

		f.repo.EXPECT().CancelOpenByParking(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(bookings, nil)
		// The third one runs out of time at 8 seconds.
		f.refunder.EXPECT().RefundBookingPayment(gomock.Any(), gomock.Any()).Times(3).
			DoAndReturn(func(ctx context.Context, _ *aggregate.Booking) (bool, error) {
				select {
				case <-time.After(3 * time.Second):
					return true, nil
				case <-ctx.Done():
					return false, ctx.Err()
				}
			})
		f.repo.EXPECT().FinishCallOff(gomock.Any(), gomock.Any()).Return(true, nil).Times(2)
		f.events.EXPECT().BookingCalledOff(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).Times(2)

		core, logs := observer.New(zap.WarnLevel)
		start := time.Now()

		err := f.svc.CancelListingBookings(logger.WithCtx(t.Context(), zap.New(core)), uuid.New(), entity.CallOffListingDeleted)
		if err != nil || time.Since(start) != 8*time.Second {
			t.Errorf("CancelListingBookings = %v after %v", err, time.Since(start))
		}

		if left := logs.FilterFieldKey("left").All(); len(left) != 1 || left[0].ContextMap()["left"] != int64(7) {
			t.Errorf("logged %+v, want 7 bookings left", logs.All())
		}
	})
}

// TestWebhook_PublishesAPaidBooking checks when a payment that succeeds tells the owner about the booking.
func TestWebhook_PublishesAPaidBooking(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		eventType  string
		changed    bool
		bookingErr error
		status     entity.BookingStatus
		readsIt    bool
		publishes  bool
	}{
		"a pending booking is published": {
			eventType: payment.EventPaymentIntentSucceeded, changed: true, status: entity.BookingStatusPending, readsIt: true, publishes: true,
		},
		"another event settled the payment first": {eventType: payment.EventPaymentIntentSucceeded, changed: false},
		"the owner confirmed it before it was paid": {
			eventType: payment.EventPaymentIntentSucceeded, changed: true, status: entity.BookingStatusActive, readsIt: true,
		},
		"the booking is deleted": {
			eventType: payment.EventPaymentIntentSucceeded, changed: true, bookingErr: repoerrs.ErrBookingNotFound, readsIt: true,
		},
		"the payment failed": {eventType: payment.EventPaymentIntentPaymentFailed, changed: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			f := newPaymentFixture(t)
			booking := testBooking(uuid.New(), tc.status)
			record := linkedPayment(booking, entity.PaymentStatusPending, "pi_1")

			f.gateway.EXPECT().ParseWebhookEvent(gomock.Any(), "sig").
				Return(&payment.WebhookEvent{ID: "evt_1", Type: tc.eventType, IntentID: "pi_1"}, nil)
			f.payments.EXPECT().GetEvent(gomock.Any(), "evt_1").Return(false, nil)
			f.payments.EXPECT().GetByStripePaymentIntentID(gomock.Any(), "pi_1").Return(record, nil)
			f.payments.EXPECT().ChangeUnsettledStatus(inTx(), record.ID, gomock.Any()).Return(tc.changed, nil)
			f.payments.EXPECT().AddEvent(gomock.Any(), tc.eventType, "evt_1").Return(nil)

			if tc.readsIt {
				f.bookings.EXPECT().GetByID(inTx(), booking.ID).Return(booking, tc.bookingErr)
			}

			if tc.publishes {
				f.events.EXPECT().BookingRequested(inTx(), booking, booking.StartTime.Add(-2*time.Hour)).Return(nil)
			}

			if err := f.svc.HandleWebhookEvent(t.Context(), nil, "sig"); err != nil {
				t.Errorf("HandleWebhookEvent: %v", err)
			}
		})
	}
}
