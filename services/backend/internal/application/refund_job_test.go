package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/estmaxime/parkly/internal/application"
	appdto "github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/domain/aggregate"
	"github.com/estmaxime/parkly/internal/domain/entity"
	repomocks "github.com/estmaxime/parkly/mocks/repository"
	pkgpayment "github.com/estmaxime/parkly/pkg/payment"
	stripepkg "github.com/estmaxime/parkly/pkg/payment/stripe"
)

var errJobTest = errors.New("connection reset")

func TestRefundJob_RetriesAFailedRefundUntilItSucceeds(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	reader := repomocks.NewMockRefundOwedReader(ctrl)
	refunder := repomocks.NewMockOwedPaymentRefunder(ctrl)
	core, logs := observer.New(zap.ErrorLevel)
	job := application.NewRefundJob(reader, refunder, time.Millisecond, zap.New(core))
	failing := testBooking(uuid.New(), uuid.New(), uuid.New(), entity.BookingStatusRejected)
	other := testBooking(uuid.New(), uuid.New(), uuid.New(), entity.BookingStatusCancelled)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	gomock.InOrder(
		reader.EXPECT().GetRefundOwed(gomock.Any(), gomock.Any()).Return([]*aggregate.Booking{failing, other}, nil),
		refunder.EXPECT().RefundOwedPayment(gomock.Any(), failing).Return(errJobTest),
		// A failure doesn't hold up the other bookings.
		refunder.EXPECT().RefundOwedPayment(gomock.Any(), other).Return(nil),
		// A failed check is retried as well.
		reader.EXPECT().GetRefundOwed(gomock.Any(), gomock.Any()).Return(nil, errJobTest),
		reader.EXPECT().GetRefundOwed(gomock.Any(), gomock.Any()).Return([]*aggregate.Booking{failing}, nil),
		refunder.EXPECT().RefundOwedPayment(gomock.Any(), failing).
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
	reader := repomocks.NewMockRefundOwedReader(ctrl)
	job := application.NewRefundJob(reader, repomocks.NewMockOwedPaymentRefunder(ctrl), time.Hour, zap.NewNop())

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	reader.EXPECT().GetRefundOwed(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, calledOffBefore time.Time) ([]*aggregate.Booking, error) {
			cancel()

			if age := time.Since(calledOffBefore); age < 15*time.Minute || age > 16*time.Minute {
				t.Errorf("expected a cutoff 15 minutes ago, got %s", age)
			}

			return nil, nil
		})

	job.Run(ctx)
}

// TestRefundJob_RefundsAPaymentThatSucceedsAfterTheRejection follows a driver who was still paying when
// their booking was rejected: nothing to refund at first, then Stripe reports the payment, then the job
// refunds it.
func TestRefundJob_RefundsAPaymentThatSucceedsAfterTheRejection(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	payments := repomocks.NewMockPaymentRepository(ctrl)
	reader := repomocks.NewMockRefundOwedReader(ctrl)
	booking := testBooking(uuid.New(), uuid.New(), uuid.New(), entity.BookingStatusRejected)
	bookingID := booking.ID.UUID()
	late := paymentRecord(uuid.New(), booking.UserID.UUID(), booking.ParkingID.UUID(), "pi_late", entity.PaymentStatusPending, 1600)
	late.BookingID = &bookingID
	intent := &pkgpayment.PaymentIntentDetails{
		IntentID: "pi_late", Metadata: map[string]string{testPaymentMetadataBookingID: bookingID.String()},
		Status: "processing", AmountCents: 1600, AmountReceivedCents: 0,
	}
	gateway := &paymentGatewayStub{
		intents:      map[string]*pkgpayment.PaymentIntentDetails{"pi_late": intent},
		webhookEvent: &pkgpayment.WebhookEvent{ID: "evt_1", Type: stripepkg.EventPaymentIntentSucceeded, IntentID: "pi_late"},
	}
	service := application.NewPaymentService(gateway, nil, payments, nil)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	payments.EXPECT().GetByBookingID(gomock.Any(), bookingID).Return([]*appdto.Payment{late}, nil).AnyTimes()
	payments.EXPECT().GetByUserID(gomock.Any(), booking.UserID.UUID()).Return([]*appdto.Payment{late}, nil).AnyTimes()
	payments.EXPECT().ChangeUnsettledStatus(gomock.Any(), late.ID, entity.PaymentStatusPaid).
		DoAndReturn(func(_ context.Context, _ uuid.UUID, status entity.PaymentStatus) error {
			late.Status = string(status)

			return nil
		})
	payments.EXPECT().ChangeStatus(gomock.Any(), late.ID, entity.PaymentStatusRefunded).
		DoAndReturn(func(_ context.Context, _ uuid.UUID, status entity.PaymentStatus) error {
			late.Status = string(status)

			cancel() // stops the job

			return nil
		})

	if err := service.RefundBookingPayment(t.Context(), booking); err != nil || len(gateway.refunds) != 0 {
		t.Fatalf("a payment that hasn't succeeded needs no refund, got %v and %+v", err, gateway.refunds)
	}

	intent.Status, intent.AmountReceivedCents = pkgpayment.PaymentIntentStatusSucceeded, 1600

	payments.EXPECT().GetEvent(gomock.Any(), "evt_1").Return(false, nil)
	payments.EXPECT().AddEvent(gomock.Any(), stripepkg.EventPaymentIntentSucceeded, "evt_1").Return(nil)
	payments.EXPECT().GetByStripePaymentIntentID(gomock.Any(), "pi_late").Return(late, nil)

	if err := service.HandleWebhookEvent(t.Context(), nil, "sig"); err != nil || late.Status != string(entity.PaymentStatusPaid) {
		t.Fatalf("webhook = %v, payment status %s", err, late.Status)
	}

	reader.EXPECT().GetRefundOwed(gomock.Any(), gomock.Any()).Return([]*aggregate.Booking{booking}, nil)
	application.NewRefundJob(reader, service, time.Hour, zap.NewNop()).Run(ctx)

	wantKey := "booking-refund-" + bookingID.String() + "-" + late.ID.String()
	if late.Status != string(entity.PaymentStatusRefunded) || len(gateway.refunds) != 1 || gateway.refunds[0].idempotencyKey != wantKey {
		t.Fatalf("expected one refund of the late payment, got status %s and %+v", late.Status, gateway.refunds)
	}
}
