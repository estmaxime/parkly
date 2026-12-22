package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/payment"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
	repomocks "github.com/estmaxime/parkly/services/booking-payment/mocks/repository"
)

func TestRefundJob_RetriesAFailedRefundUntilItSucceeds(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	reader := repomocks.NewMockUnfinishedCallOffReader(ctrl)
	finisher := repomocks.NewMockCallOffFinisher(ctrl)
	core, logs := observer.New(zap.ErrorLevel)
	job := service.NewRefundJob(reader, finisher, time.Millisecond, zap.New(core))
	failing := testBooking(uuid.New(), entity.BookingStatusRejected)
	other := testBooking(uuid.New(), entity.BookingStatusCancelled)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	gomock.InOrder(
		reader.EXPECT().GetUnfinishedCallOffs(gomock.Any(), gomock.Any()).Return([]*aggregate.Booking{failing, other}, nil),
		finisher.EXPECT().FinishCallOff(gomock.Any(), failing).Return(errTestDB),
		// A failure doesn't hold up the other bookings.
		finisher.EXPECT().FinishCallOff(gomock.Any(), other).Return(nil),
		// A failed check is retried as well.
		reader.EXPECT().GetUnfinishedCallOffs(gomock.Any(), gomock.Any()).Return(nil, errTestDB),
		reader.EXPECT().GetUnfinishedCallOffs(gomock.Any(), gomock.Any()).Return([]*aggregate.Booking{failing}, nil),
		finisher.EXPECT().FinishCallOff(gomock.Any(), failing).
			DoAndReturn(func(context.Context, *aggregate.Booking) error {
				cancel()

				return nil
			}),
	)

	job.Run(ctx)

	entries := logs.All()
	if len(entries) != 2 || entries[0].ContextMap()["booking_id"] != failing.ID.String() {
		t.Fatalf("expected an error for the failed refund and one for the failed check, got %+v", entries)
	}
}

// A cancel or reject puts the booking's status back when its refund fails, so
// the job leaves bookings alone that were called off only just now.
func TestRefundJob_LeavesFreshlyCalledOffBookingsAlone(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	reader := repomocks.NewMockUnfinishedCallOffReader(ctrl)
	job := service.NewRefundJob(reader, repomocks.NewMockCallOffFinisher(ctrl), time.Hour, zap.NewNop())

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	reader.EXPECT().GetUnfinishedCallOffs(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, calledOffBefore time.Time) ([]*aggregate.Booking, error) {
			cancel()

			if age := time.Since(calledOffBefore); age < 15*time.Minute || age > 16*time.Minute {
				t.Errorf("expected a cutoff 15 minutes ago, got %s", age)
			}

			return nil, nil
		})

	job.Run(ctx)
}

// TestRefundJob_RefundsAPaymentThatSucceedsAfterTheRejection follows a driver
// who was still paying when their booking was rejected: nothing to refund at
// first, so the rejection is published, then Stripe reports the payment, then the
// job refunds it and publishes nothing more.
func TestRefundJob_RefundsAPaymentThatSucceedsAfterTheRejection(t *testing.T) {
	t.Parallel()

	f, b := newPaymentFixture(t), newBookingFixture(t)
	bookings := service.NewBookingService(fakeTx{}, b.events, b.repo, b.cache, b.parkingOperation, f.svc)
	booking := testBooking(uuid.New(), entity.BookingStatusRejected)
	late := linkedPayment(booking, entity.PaymentStatusPending, "pi_late")
	intent := &payment.PaymentIntentDetails{
		IntentID: "pi_late", Metadata: map[string]string{"booking_id": booking.ID.String()},
		Status: "processing", AmountCents: 1600, AmountReceivedCents: 0,
	}

	f.payments.EXPECT().GetByBookingID(gomock.Any(), booking.ID.UUID()).Return([]*dto.Payment{late}, nil).AnyTimes()
	f.payments.EXPECT().GetByUserID(gomock.Any(), booking.UserID.UUID()).Return([]*dto.Payment{late}, nil).AnyTimes()
	f.gateway.EXPECT().GetPaymentIntent(gomock.Any(), "pi_late").Return(intent, nil).AnyTimes()

	// The event is pending the first time only.
	gomock.InOrder(
		b.repo.EXPECT().FinishCallOff(inTx(), booking.ID).Return(true, nil),
		b.events.EXPECT().BookingCalledOff(inTx(), booking, nil).Return(nil),
		b.repo.EXPECT().FinishCallOff(inTx(), booking.ID).Return(false, nil),
	)

	if err := bookings.FinishCallOff(t.Context(), booking); err != nil || late.Status != entity.PaymentStatusPending {
		t.Fatalf("a payment that hasn't succeeded needs no refund, got %v and status %s", err, late.Status)
	}

	intent.Status, intent.AmountReceivedCents = payment.PaymentIntentStatusSucceeded, 1600

	f.gateway.EXPECT().ParseWebhookEvent(gomock.Any(), "sig").
		Return(&payment.WebhookEvent{ID: "evt_1", Type: payment.EventPaymentIntentSucceeded, IntentID: "pi_late"}, nil)
	f.payments.EXPECT().GetEvent(gomock.Any(), "evt_1").Return(false, nil)
	f.payments.EXPECT().GetByStripePaymentIntentID(gomock.Any(), "pi_late").Return(late, nil)
	f.payments.EXPECT().ChangeUnsettledStatus(inTx(), late.ID, entity.PaymentStatusPaid).
		DoAndReturn(func(context.Context, uuid.UUID, entity.PaymentStatus) (bool, error) {
			late.Status = entity.PaymentStatusPaid

			return true, nil
		})
	f.bookings.EXPECT().GetByID(inTx(), booking.ID).Return(booking, nil) // rejected, so not published
	f.payments.EXPECT().AddEvent(gomock.Any(), payment.EventPaymentIntentSucceeded, "evt_1").Return(nil)

	if err := f.svc.HandleWebhookEvent(t.Context(), nil, "sig"); err != nil || late.Status != entity.PaymentStatusPaid {
		t.Fatalf("webhook = %v, payment status %s", err, late.Status)
	}

	reader := repomocks.NewMockUnfinishedCallOffReader(gomock.NewController(t))

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	reader.EXPECT().GetUnfinishedCallOffs(gomock.Any(), gomock.Any()).Return([]*aggregate.Booking{booking}, nil)
	f.gateway.EXPECT().
		RefundPaymentIntent(gomock.Any(), "pi_late", int64(1600), "booking-refund-"+booking.ID.String()+"-"+late.ID.String()).
		Return(&payment.RefundPaymentResult{RefundID: "re_1"}, nil)
	f.payments.EXPECT().ChangeStatus(gomock.Any(), late.ID, entity.PaymentStatusRefunded).
		DoAndReturn(func(context.Context, uuid.UUID, entity.PaymentStatus) error {
			late.Status = entity.PaymentStatusRefunded

			cancel()

			return nil
		})

	service.NewRefundJob(reader, bookings, time.Hour, zap.NewNop()).Run(ctx)

	if late.Status != entity.PaymentStatusRefunded {
		t.Fatalf("expected the late payment to be refunded, got %s", late.Status)
	}
}
