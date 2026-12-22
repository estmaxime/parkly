package service_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/payment"
	repoerrs "github.com/estmaxime/parkly/services/booking-payment/internal/repository/errs"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/errs"
	repomocks "github.com/estmaxime/parkly/services/booking-payment/mocks/repository"
)

type paymentFixture struct {
	svc         *service.PaymentService
	events      *repomocks.MockEventPublisher
	gateway     *repomocks.MockPaymentGateway
	payments    *repomocks.MockPaymentRepository
	customers   *repomocks.MockStripeCustomerRepository
	userService *repomocks.MockUserService
	bookings    *repomocks.MockPaymentBookingReader
}

// newPaymentFixture returns a PaymentService on a mocked payment provider: nothing calls Stripe.
func newPaymentFixture(t *testing.T) paymentFixture {
	t.Helper()

	ctrl := gomock.NewController(t)
	f := paymentFixture{
		events:      repomocks.NewMockEventPublisher(ctrl),
		gateway:     repomocks.NewMockPaymentGateway(ctrl),
		payments:    repomocks.NewMockPaymentRepository(ctrl),
		customers:   repomocks.NewMockStripeCustomerRepository(ctrl),
		userService: repomocks.NewMockUserService(ctrl),
		bookings:    repomocks.NewMockPaymentBookingReader(ctrl),
	}
	f.svc = service.NewPaymentService(fakeTx{}, f.events, f.gateway, f.payments, f.customers, f.userService, f.bookings)

	return f
}

func intentFor(intentID string) *payment.CreatePaymentResult {
	return &payment.CreatePaymentResult{
		IntentID: intentID, ClientSecret: intentID + "_secret", EphemeralKey: "ek_test", CustomerID: "cus_test",
	}
}

func linkedPayment(booking *aggregate.Booking, status entity.PaymentStatus, intentID string) *dto.Payment {
	bookingID, parkingID := booking.ID.UUID(), booking.ParkingID.UUID()

	return &dto.Payment{
		ID: uuid.New(), UserID: booking.UserID.UUID(), ParkingID: &parkingID, BookingID: &bookingID, Status: status,
		StripePaymentIntentID: &intentID, Amount: booking.Price, CreatedAt: booking.CreatedAt.Add(time.Minute),
	}
}

func TestCreatePayment(t *testing.T) {
	t.Parallel()

	t.Run("201: a new PaymentIntent for the booking's stored price", func(t *testing.T) {
		t.Parallel()

		f := newPaymentFixture(t)
		driverID := uuid.New()
		booking := testBooking(driverID, entity.BookingStatusPending)

		f.bookings.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)
		f.payments.EXPECT().GetByBookingID(gomock.Any(), booking.ID.UUID()).Return(nil, nil)
		f.customers.EXPECT().GetStripeCustomerID(gomock.Any(), driverID).Return("cus_test", nil)
		f.gateway.EXPECT().CreatePaymentIntent(gomock.Any(), "cus_test", int64(1600), "eur", gomock.Any()).
			DoAndReturn(func(_ any, _ string, _ int64, _ string, options *payment.CreatePaymentIntentOptions) (*payment.CreatePaymentResult, error) {
				if options.IdempotencyKey != "booking-payment-"+booking.ID.String() || options.Metadata["booking_id"] != booking.ID.String() {
					t.Errorf("unexpected intent options %+v", options)
				}

				return intentFor("pi_new"), nil
			})
		f.payments.EXPECT().GetByStripePaymentIntentID(gomock.Any(), "pi_new").Return(nil, repoerrs.ErrPaymentNotFound)
		f.payments.EXPECT().CreatePayment(gomock.Any(), gomock.Any()).DoAndReturn(func(_ any, p *dto.Payment) error {
			if p.Status != entity.PaymentStatusPending || p.Amount != booking.Price || *p.BookingID != booking.ID.UUID() {
				t.Errorf("unexpected payment %+v", p)
			}

			return nil
		})

		checkout, created, err := f.svc.CreatePayment(t.Context(), driverID, booking.ID.UUID())
		if err != nil || !created {
			t.Fatalf("CreatePayment = (%+v, %v, %v)", checkout, created, err)
		}

		if checkout.Amount != booking.Price || checkout.ClientSecret != "pi_new_secret" {
			t.Fatalf("unexpected checkout %+v", checkout)
		}
	})

	t.Run("200: the same unfinished payment when called again", func(t *testing.T) {
		t.Parallel()

		f := newPaymentFixture(t)
		driverID := uuid.New()
		booking := testBooking(driverID, entity.BookingStatusPending)
		existing := linkedPayment(booking, entity.PaymentStatusPending, "pi_same")

		f.bookings.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)
		f.payments.EXPECT().GetByBookingID(gomock.Any(), booking.ID.UUID()).Return([]*dto.Payment{existing}, nil)
		f.customers.EXPECT().GetStripeCustomerID(gomock.Any(), driverID).Return("cus_test", nil)
		// Stripe's idempotency key returns the same PaymentIntent.
		f.gateway.EXPECT().CreatePaymentIntent(gomock.Any(), "cus_test", int64(1600), "eur", gomock.Any()).Return(intentFor("pi_same"), nil)
		f.payments.EXPECT().GetByStripePaymentIntentID(gomock.Any(), "pi_same").Return(existing, nil)

		checkout, created, err := f.svc.CreatePayment(t.Context(), driverID, booking.ID.UUID())
		if err != nil || created || checkout.PaymentID != existing.ID {
			t.Fatalf("CreatePayment = (%+v, %v, %v)", checkout, created, err)
		}
	})

	t.Run("200 when a concurrent call stored the PaymentIntent first", func(t *testing.T) {
		t.Parallel()

		f := newPaymentFixture(t)
		driverID := uuid.New()
		booking := testBooking(driverID, entity.BookingStatusActive)
		stored := linkedPayment(booking, entity.PaymentStatusPending, "pi_race")

		f.bookings.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)
		f.payments.EXPECT().GetByBookingID(gomock.Any(), booking.ID.UUID()).Return(nil, nil)
		f.customers.EXPECT().GetStripeCustomerID(gomock.Any(), driverID).Return("cus_test", nil)
		f.gateway.EXPECT().CreatePaymentIntent(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(intentFor("pi_race"), nil)
		gomock.InOrder(
			f.payments.EXPECT().GetByStripePaymentIntentID(gomock.Any(), "pi_race").Return(nil, repoerrs.ErrPaymentNotFound),
			f.payments.EXPECT().CreatePayment(gomock.Any(), gomock.Any()).Return(repoerrs.ErrConstraintViolation),
			f.payments.EXPECT().GetByStripePaymentIntentID(gomock.Any(), "pi_race").Return(stored, nil),
		)

		checkout, created, err := f.svc.CreatePayment(t.Context(), driverID, booking.ID.UUID())
		if err != nil || created || checkout.PaymentID != stored.ID {
			t.Fatalf("CreatePayment = (%+v, %v, %v)", checkout, created, err)
		}
	})

	t.Run("403 for someone else's booking", func(t *testing.T) {
		t.Parallel()

		f := newPaymentFixture(t)
		booking := testBooking(uuid.New(), entity.BookingStatusPending)
		f.bookings.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)

		_, _, err := f.svc.CreatePayment(t.Context(), uuid.New(), booking.ID.UUID())
		expectErr(t, err, errs.ErrorNotOwner)
	})

	t.Run("404 for a missing booking", func(t *testing.T) {
		t.Parallel()

		f := newPaymentFixture(t)
		bookingID := uuid.New()
		f.bookings.EXPECT().GetByID(gomock.Any(), entity.BookingID(bookingID)).Return(nil, repoerrs.ErrBookingNotFound)

		_, _, err := f.svc.CreatePayment(t.Context(), uuid.New(), bookingID)
		expectErr(t, err, errs.ErrorBookingNotFound)
	})

	for _, status := range []entity.BookingStatus{entity.BookingStatusCancelled, entity.BookingStatusRejected} {
		t.Run("409 for a "+string(status)+" booking", func(t *testing.T) {
			t.Parallel()

			f := newPaymentFixture(t)
			driverID := uuid.New()
			booking := testBooking(driverID, status)
			f.bookings.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)

			_, _, err := f.svc.CreatePayment(t.Context(), driverID, booking.ID.UUID())
			expectErr(t, err, errs.ErrorBookingNotPayable)
		})
	}

	t.Run("409 for a booking that is already paid", func(t *testing.T) {
		t.Parallel()

		f := newPaymentFixture(t)
		driverID := uuid.New()
		booking := testBooking(driverID, entity.BookingStatusActive)
		f.bookings.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)
		f.payments.EXPECT().GetByBookingID(gomock.Any(), booking.ID.UUID()).
			Return([]*dto.Payment{linkedPayment(booking, entity.PaymentStatusPaid, "pi_paid")}, nil)

		_, _, err := f.svc.CreatePayment(t.Context(), driverID, booking.ID.UUID())
		expectErr(t, err, errs.ErrorBookingNotPayable)
	})

	t.Run("503 for a user without a Stripe customer while the user service can't be reached", func(t *testing.T) {
		t.Parallel()

		f := newPaymentFixture(t)
		driverID := uuid.New()
		booking := testBooking(driverID, entity.BookingStatusPending)

		f.bookings.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)
		f.payments.EXPECT().GetByBookingID(gomock.Any(), booking.ID.UUID()).Return(nil, nil)
		f.customers.EXPECT().GetStripeCustomerID(gomock.Any(), driverID).Return("", repoerrs.ErrStripeCustomerNotFound)
		f.userService.EXPECT().GetEmail(gomock.Any(), driverID).Return("", errs.ErrDependencyUnavailable("down", errTestDB))

		_, _, err := f.svc.CreatePayment(t.Context(), driverID, booking.ID.UUID())
		expectErr(t, err, errs.ErrorDependencyUnavailable)
	})

	t.Run("the first payment of a user creates and stores the Stripe customer", func(t *testing.T) {
		t.Parallel()

		f := newPaymentFixture(t)
		driverID := uuid.New()
		booking := testBooking(driverID, entity.BookingStatusPending)

		f.bookings.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil)
		f.payments.EXPECT().GetByBookingID(gomock.Any(), booking.ID.UUID()).Return(nil, nil)
		f.customers.EXPECT().GetStripeCustomerID(gomock.Any(), driverID).Return("", repoerrs.ErrStripeCustomerNotFound)
		f.userService.EXPECT().GetEmail(gomock.Any(), driverID).Return("driver@example.com", nil)
		f.gateway.EXPECT().CreateCustomer(gomock.Any(), "driver@example.com", driverID.String()).Return("cus_new", nil)
		f.customers.EXPECT().SaveStripeCustomerID(gomock.Any(), driverID, "cus_new").Return(nil)
		f.gateway.EXPECT().CreatePaymentIntent(gomock.Any(), "cus_new", int64(1600), "eur", gomock.Any()).Return(intentFor("pi_first"), nil)
		f.payments.EXPECT().GetByStripePaymentIntentID(gomock.Any(), "pi_first").Return(nil, repoerrs.ErrPaymentNotFound)
		f.payments.EXPECT().CreatePayment(gomock.Any(), gomock.Any()).Return(nil)

		if _, created, err := f.svc.CreatePayment(t.Context(), driverID, booking.ID.UUID()); err != nil || !created {
			t.Fatalf("CreatePayment = (%v, %v)", created, err)
		}
	})
}

func TestGetPayment(t *testing.T) {
	t.Parallel()

	booking := testBooking(uuid.New(), entity.BookingStatusActive)
	record := linkedPayment(booking, entity.PaymentStatusPaid, "pi_get")

	for name, tc := range map[string]struct {
		caller dto.Caller
		want   error
	}{
		"the payer reads it":   {caller: dto.Caller{ID: record.UserID, Admin: false}, want: nil},
		"an admin reads it":    {caller: dto.Caller{ID: uuid.New(), Admin: true}, want: nil},
		"anyone else gets 403": {caller: dto.Caller{ID: uuid.New(), Admin: false}, want: errs.ErrorNotOwner},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			f := newPaymentFixture(t)
			f.payments.EXPECT().GetPaymentByID(gomock.Any(), record.ID).Return(record, nil)

			got, err := f.svc.GetPayment(t.Context(), record.ID, tc.caller)
			if tc.want != nil {
				expectErr(t, err, tc.want)

				return
			}

			if err != nil || got.ID != record.ID {
				t.Fatalf("GetPayment = (%+v, %v)", got, err)
			}
		})
	}

	t.Run("404 for a missing payment", func(t *testing.T) {
		t.Parallel()

		f := newPaymentFixture(t)
		paymentID := uuid.New()
		f.payments.EXPECT().GetPaymentByID(gomock.Any(), paymentID).Return(nil, repoerrs.ErrPaymentNotFound)

		_, err := f.svc.GetPayment(t.Context(), paymentID, dto.Caller{ID: uuid.New(), Admin: true})
		expectErr(t, err, errs.ErrorPaymentNotFound)
	})
}

func TestRefundBookingPayment(t *testing.T) {
	t.Parallel()

	t.Run("a verified paid payment is refunded for the booking's price and marked refunded", func(t *testing.T) {
		t.Parallel()

		f := newPaymentFixture(t)
		booking := testBooking(uuid.New(), entity.BookingStatusCancelled)
		paid := linkedPayment(booking, entity.PaymentStatusPaid, "pi_refund")

		f.payments.EXPECT().GetByBookingID(gomock.Any(), booking.ID.UUID()).Return([]*dto.Payment{paid}, nil)
		f.gateway.EXPECT().GetPaymentIntent(gomock.Any(), "pi_refund").Return(&payment.PaymentIntentDetails{
			IntentID: "pi_refund", Metadata: map[string]string{"booking_id": booking.ID.String()},
			Status: payment.PaymentIntentStatusSucceeded, AmountCents: 1600, AmountReceivedCents: 1600,
		}, nil)
		f.gateway.EXPECT().RefundPaymentIntent(gomock.Any(), "pi_refund", int64(1600), "booking-refund-"+booking.ID.String()+"-"+paid.ID.String()).
			Return(&payment.RefundPaymentResult{RefundID: "re_1"}, nil)
		f.payments.EXPECT().ChangeStatus(gomock.Any(), paid.ID, entity.PaymentStatusRefunded).Return(nil)

		if refunded, err := f.svc.RefundBookingPayment(t.Context(), booking); err != nil || !refunded {
			t.Fatalf("RefundBookingPayment = %t, %v", refunded, err)
		}
	})

	t.Run("an unpaid booking needs no refund", func(t *testing.T) {
		t.Parallel()

		f := newPaymentFixture(t)
		booking := testBooking(uuid.New(), entity.BookingStatusCancelled)
		f.payments.EXPECT().GetByBookingID(gomock.Any(), booking.ID.UUID()).Return(nil, nil)
		f.payments.EXPECT().GetByUserID(gomock.Any(), booking.UserID.UUID()).Return(nil, nil)

		if refunded, err := f.svc.RefundBookingPayment(t.Context(), booking); err != nil || refunded {
			t.Fatalf("RefundBookingPayment = %t, %v", refunded, err)
		}
	})

	t.Run("an already refunded payment isn't refunded again", func(t *testing.T) {
		t.Parallel()

		f := newPaymentFixture(t)
		booking := testBooking(uuid.New(), entity.BookingStatusCancelled)
		f.payments.EXPECT().GetByBookingID(gomock.Any(), booking.ID.UUID()).
			Return([]*dto.Payment{linkedPayment(booking, entity.PaymentStatusRefunded, "pi_done")}, nil)

		if refunded, err := f.svc.RefundBookingPayment(t.Context(), booking); err != nil || !refunded {
			t.Fatalf("RefundBookingPayment = %t, %v", refunded, err)
		}
	})

	t.Run("a paid payment Stripe doesn't confirm is an internal error, not a refund", func(t *testing.T) {
		t.Parallel()

		f := newPaymentFixture(t)
		booking := testBooking(uuid.New(), entity.BookingStatusCancelled)
		paid := linkedPayment(booking, entity.PaymentStatusPaid, "pi_unverified")

		f.payments.EXPECT().GetByBookingID(gomock.Any(), booking.ID.UUID()).Return([]*dto.Payment{paid}, nil)
		f.gateway.EXPECT().GetPaymentIntent(gomock.Any(), "pi_unverified").Return(&payment.PaymentIntentDetails{
			IntentID: "pi_unverified", Metadata: nil, Status: "requires_payment_method", AmountCents: 1600, AmountReceivedCents: 0,
		}, nil)

		_, err := f.svc.RefundBookingPayment(t.Context(), booking)
		expectErr(t, err, errs.ErrorInternal)
	})
}

// "Nothing was paid" is published, so a paid payment that can't be matched must not pass for it.
func TestRefundBookingPayment_FailsWhenNoPaymentMatches(t *testing.T) {
	t.Parallel()

	f := newPaymentFixture(t)
	booking := testBooking(uuid.New(), entity.BookingStatusRejected)
	otherAmount := linkedPayment(booking, entity.PaymentStatusPaid, "pi_other_amount")
	otherAmount.Amount.AmountCents++

	f.payments.EXPECT().GetByBookingID(gomock.Any(), booking.ID.UUID()).Return([]*dto.Payment{otherAmount}, nil)
	f.payments.EXPECT().GetByUserID(gomock.Any(), booking.UserID.UUID()).Return([]*dto.Payment{otherAmount}, nil)

	_, err := f.svc.RefundBookingPayment(t.Context(), booking)
	expectErr(t, err, errs.ErrorInternal)
}
