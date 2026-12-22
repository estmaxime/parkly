package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/estmaxime/parkly/internal/application"
	appdto "github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/application/errs"
	"github.com/estmaxime/parkly/internal/domain/aggregate"
	"github.com/estmaxime/parkly/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/internal/infrastructure/repository/errs"
	repomocks "github.com/estmaxime/parkly/mocks/repository"
	pkgpayment "github.com/estmaxime/parkly/pkg/payment"
	stripepkg "github.com/estmaxime/parkly/pkg/payment/stripe"
	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
)

const (
	testPaymentMetadataBookingID = "booking_id"
	testPaymentMetadataSpotID    = "spot_id"
	testPaymentMetadataUserID    = "user_id"
)

type PaymentApplicationSuite struct{}

func TestPaymentApplicationSuite(t *testing.T) {
	testCases := []applicationTestCase[PaymentApplicationSuite]{
		{name: "CreatePaymentRejectsOtherCurrency", run: (*PaymentApplicationSuite).TestCreatePaymentRejectsOtherCurrency},
		{name: "CreatePaymentChargesBookingPrice", run: (*PaymentApplicationSuite).TestCreatePaymentChargesBookingPrice},
		{name: "CreatePaymentRejectsNonBooker", run: (*PaymentApplicationSuite).TestCreatePaymentRejectsNonBooker},
		{name: "CreatePaymentRejectsCancelledOrRejectedBooking", run: (*PaymentApplicationSuite).TestCreatePaymentRejectsCancelledOrRejectedBooking},
		{name: "CreatePaymentBookingNotFound", run: (*PaymentApplicationSuite).TestCreatePaymentBookingNotFound},
		{name: "CreatePaymentReturnsExistingIntentOnlyWhenRecordMatchesRequest", run: (*PaymentApplicationSuite).TestCreatePaymentReturnsExistingIntentOnlyWhenRecordMatchesRequest},
		{name: "CreatePaymentRejectsExistingIntentForDifferentRequest", run: (*PaymentApplicationSuite).TestCreatePaymentRejectsExistingIntentForDifferentRequest},
		{name: "GetPaymentChecksOwnership", run: (*PaymentApplicationSuite).TestGetPaymentChecksOwnership},
		{name: "RefundBookingPaymentBranches", run: (*PaymentApplicationSuite).TestRefundBookingPaymentBranches},
		{name: "RefundBookingPaymentFallsBackToUserPayments", run: (*PaymentApplicationSuite).TestRefundBookingPaymentFallsBackToUserPayments},
		{name: "RefundBookingPaymentUsesClosestLegacyPaymentAfterBookingCreation", run: (*PaymentApplicationSuite).TestRefundBookingPaymentUsesClosestLegacyPaymentAfterBookingCreation},
		{name: "RefundBookingPaymentRejectsInvalidCandidates", run: (*PaymentApplicationSuite).TestRefundBookingPaymentRejectsInvalidCandidates},
		{name: "HandleWebhookEventUpdatesPaymentStatus", run: (*PaymentApplicationSuite).TestHandleWebhookEventUpdatesPaymentStatus},
		{name: "HandleWebhookEventSkipsDuplicateOrUnlinkedEvents", run: (*PaymentApplicationSuite).TestHandleWebhookEventSkipsDuplicateOrUnlinkedEvents},
		{name: "HandleWebhookEventErrorBranches", run: (*PaymentApplicationSuite).TestHandleWebhookEventErrorBranches},
	}

	runApplicationTestSuite(t, &PaymentApplicationSuite{}, testCases)
}

type paymentGatewayStub struct {
	createCustomerResult string
	createCustomerErr    error
	createResult         *pkgpayment.CreatePaymentResult
	createErr            error
	createOptions        []*pkgpayment.CreatePaymentIntentOptions
	createAmounts        []int64
	createCurrencies     []string
	intents              map[string]*pkgpayment.PaymentIntentDetails
	getIntentErr         error
	refundErr            error
	refunds              []refundCall
	webhookEvent         *pkgpayment.WebhookEvent
	webhookErr           error
}

type refundCall struct {
	intentID       string
	amountCents    int64
	idempotencyKey string
}

func (g *paymentGatewayStub) CreateCustomer(_ context.Context, _, _ string) (string, error) {
	if g.createCustomerErr != nil {
		return "", g.createCustomerErr
	}
	if g.createCustomerResult != "" {
		return g.createCustomerResult, nil
	}
	return "cus_test", nil
}

func (g *paymentGatewayStub) CreatePaymentIntent(_ context.Context, _ string, amountCents int64, currency string, options *pkgpayment.CreatePaymentIntentOptions) (*pkgpayment.CreatePaymentResult, error) {
	g.createOptions = append(g.createOptions, options)
	g.createAmounts = append(g.createAmounts, amountCents)
	g.createCurrencies = append(g.createCurrencies, currency)

	if g.createErr != nil {
		return nil, g.createErr
	}
	if g.createResult != nil {
		return g.createResult, nil
	}
	return &pkgpayment.CreatePaymentResult{
		IntentID:     "pi_created",
		ClientSecret: "secret",
		EphemeralKey: "eph",
		CustomerID:   "cus_test",
	}, nil
}

func (g *paymentGatewayStub) GetPaymentIntent(_ context.Context, paymentIntentID string) (*pkgpayment.PaymentIntentDetails, error) {
	if g.getIntentErr != nil {
		return nil, g.getIntentErr
	}
	intent, ok := g.intents[paymentIntentID]
	if !ok {
		return nil, errors.New("intent not found")
	}
	return intent, nil
}

func (g *paymentGatewayStub) RefundPaymentIntent(_ context.Context, paymentIntentID string, amountCents int64, idempotencyKey string) (*pkgpayment.RefundPaymentResult, error) {
	if g.refundErr != nil {
		return nil, g.refundErr
	}
	g.refunds = append(g.refunds, refundCall{
		intentID:       paymentIntentID,
		amountCents:    amountCents,
		idempotencyKey: idempotencyKey,
	})
	return &pkgpayment.RefundPaymentResult{RefundID: "re_123"}, nil
}

func (g *paymentGatewayStub) ParseWebhookEvent(_ []byte, _ string) (*pkgpayment.WebhookEvent, error) {
	if g.webhookErr != nil {
		return nil, g.webhookErr
	}
	return g.webhookEvent, nil
}

func (g *paymentGatewayStub) TestConnection(_ context.Context) error {
	return nil
}

// payableBooking is a pending booking of userID for parkingID, priced at 16.00.
func payableBooking(bookingID, userID, parkingID uuid.UUID) *aggregate.Booking {
	booking := bookingRecord(bookingID, userID, parkingID, 16)
	booking.Status = entity.BookingStatusPending

	return booking
}

func (s *PaymentApplicationSuite) TestCreatePaymentRejectsOtherCurrency(t *testing.T) {
	t.Parallel()

	for _, currency := range []string{"usd", "GBP"} {
		t.Run(currency, func(t *testing.T) {
			t.Parallel()

			// The currency is checked before anything is loaded, so no dependencies are needed.
			service := application.NewPaymentService(&paymentGatewayStub{}, nil, nil, nil)

			_, err := service.CreatePayment(context.Background(), uuid.New(), uuid.New(), currency)
			if !errors.Is(err, errs.ErrorValidationFailed) {
				t.Fatalf("expected validation error, got %v", err)
			}
		})
	}
}

func (s *PaymentApplicationSuite) TestCreatePaymentChargesBookingPrice(t *testing.T) {
	t.Parallel()

	// The client never sends the amount; an empty or lower-case currency is fine.
	for _, currency := range []string{"", "eur", "EUR"} {
		t.Run("currency "+currency, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			ctx := context.Background()
			users := repomocks.NewMockUserPaymentRepository(ctrl)
			payments := repomocks.NewMockPaymentRepository(ctrl)
			bookings := repomocks.NewMockPaymentBookingReader(ctrl)
			gateway := &paymentGatewayStub{createCustomerResult: "cus_new"}
			service := application.NewPaymentService(gateway, users, payments, bookings)
			userID := uuid.New()
			parkingID := uuid.New()
			bookingID := uuid.New()

			bookings.EXPECT().GetByID(ctx, entity.BookingID(bookingID)).Return(payableBooking(bookingID, userID, parkingID), nil)
			users.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(&entity.User{ID: entity.UserID(userID), Email: "driver@parkly.local"}, nil)
			users.EXPECT().UpdateStripeID(ctx, entity.UserID(userID), "cus_new").Return(nil)
			payments.EXPECT().GetByStripePaymentIntentID(ctx, "pi_created").Return(nil, repoerrs.ErrPaymentNotFound)
			payments.EXPECT().
				CreatePayment(ctx, gomock.Any()).
				DoAndReturn(func(_ context.Context, payment *appdto.Payment) error {
					if payment.UserID != userID || payment.SpotID == nil || *payment.SpotID != parkingID || payment.BookingID == nil || *payment.BookingID != bookingID {
						t.Fatalf("unexpected persisted payment: %+v", payment)
					}

					if payment.PriceCents != 1600 {
						t.Fatalf("expected the booking's 1600 cents to be stored, got %d", payment.PriceCents)
					}

					return nil
				})

			response, err := service.CreatePayment(ctx, userID, bookingID, currency)
			if err != nil {
				t.Fatalf("CreatePayment returned error: %v", err)
			}

			if response.IntentID != "pi_created" || len(gateway.createOptions) != 1 || gateway.createOptions[0].IdempotencyKey == "" {
				t.Fatalf("unexpected payment response/options: response=%+v options=%+v", response, gateway.createOptions)
			}

			if gateway.createAmounts[0] != 1600 || gateway.createCurrencies[0] != application.PaymentCurrency {
				t.Fatalf("expected 1600 %s to be charged, got %d %s", application.PaymentCurrency, gateway.createAmounts[0], gateway.createCurrencies[0])
			}
		})
	}
}

func (s *PaymentApplicationSuite) TestCreatePaymentRejectsNonBooker(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	ctx := context.Background()
	bookings := repomocks.NewMockPaymentBookingReader(ctrl)
	gateway := &paymentGatewayStub{}
	// No users or payments repository: nothing past the booking check may run.
	service := application.NewPaymentService(gateway, nil, nil, bookings)
	bookingID := uuid.New()

	bookings.EXPECT().GetByID(ctx, entity.BookingID(bookingID)).Return(payableBooking(bookingID, uuid.New(), uuid.New()), nil)

	_, err := service.CreatePayment(ctx, uuid.New(), bookingID, "EUR")
	if !errors.Is(err, errs.ErrorNotOwner) {
		t.Fatalf("expected not-owner error, got %v", err)
	}

	if len(gateway.createOptions) != 0 {
		t.Fatalf("no payment intent may be created, got %d", len(gateway.createOptions))
	}
}

func (s *PaymentApplicationSuite) TestCreatePaymentRejectsCancelledOrRejectedBooking(t *testing.T) {
	t.Parallel()

	for _, status := range []entity.BookingStatus{entity.BookingStatusCancelled, entity.BookingStatusRejected} {
		t.Run(string(status), func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			ctx := context.Background()
			bookings := repomocks.NewMockPaymentBookingReader(ctrl)
			service := application.NewPaymentService(&paymentGatewayStub{}, nil, nil, bookings)
			userID := uuid.New()
			bookingID := uuid.New()
			booking := payableBooking(bookingID, userID, uuid.New())
			booking.Status = status

			bookings.EXPECT().GetByID(ctx, entity.BookingID(bookingID)).Return(booking, nil)

			_, err := service.CreatePayment(ctx, userID, bookingID, "EUR")
			if !errors.Is(err, errs.ErrorValidationFailed) {
				t.Fatalf("expected validation error, got %v", err)
			}
		})
	}
}

func (s *PaymentApplicationSuite) TestCreatePaymentBookingNotFound(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	ctx := context.Background()
	bookings := repomocks.NewMockPaymentBookingReader(ctrl)
	service := application.NewPaymentService(&paymentGatewayStub{}, nil, nil, bookings)
	bookingID := uuid.New()

	bookings.EXPECT().GetByID(ctx, entity.BookingID(bookingID)).Return(nil, repoerrs.ErrBookingNotFound)

	_, err := service.CreatePayment(ctx, uuid.New(), bookingID, "EUR")
	if !errors.Is(err, errs.ErrorBookingNotFound) {
		t.Fatalf("expected booking not found, got %v", err)
	}
}

func (s *PaymentApplicationSuite) TestCreatePaymentReturnsExistingIntentOnlyWhenRecordMatchesRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	users := repomocks.NewMockUserPaymentRepository(ctrl)
	payments := repomocks.NewMockPaymentRepository(ctrl)
	bookings := repomocks.NewMockPaymentBookingReader(ctrl)
	customerID := "cus_existing"
	gateway := &paymentGatewayStub{createResult: &pkgpayment.CreatePaymentResult{
		IntentID:     "pi_existing",
		ClientSecret: "secret",
		EphemeralKey: "eph",
		CustomerID:   customerID,
	}}
	service := application.NewPaymentService(gateway, users, payments, bookings)
	userID := uuid.New()
	parkingID := uuid.New()
	bookingID := uuid.New()
	paymentID := uuid.New()
	existing := paymentRecord(paymentID, userID, parkingID, "pi_existing", entity.PaymentStatusPending, 1600)
	existing.BookingID = &bookingID

	bookings.EXPECT().GetByID(ctx, entity.BookingID(bookingID)).Return(payableBooking(bookingID, userID, parkingID), nil)
	users.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(&entity.User{ID: entity.UserID(userID), Email: "driver@parkly.local", StripeCustomerID: &customerID}, nil)
	payments.EXPECT().GetByStripePaymentIntentID(ctx, "pi_existing").Return(existing, nil)

	response, err := service.CreatePayment(ctx, userID, bookingID, "EUR")
	if err != nil {
		t.Fatalf("CreatePayment returned error: %v", err)
	}
	if response.PaymentID != paymentID {
		t.Fatalf("expected existing payment id %s, got %s", paymentID, response.PaymentID)
	}
}

func (s *PaymentApplicationSuite) TestCreatePaymentRejectsExistingIntentForDifferentRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	users := repomocks.NewMockUserPaymentRepository(ctrl)
	payments := repomocks.NewMockPaymentRepository(ctrl)
	bookings := repomocks.NewMockPaymentBookingReader(ctrl)
	gateway := &paymentGatewayStub{createResult: &pkgpayment.CreatePaymentResult{IntentID: "pi_existing", ClientSecret: "secret", EphemeralKey: "eph", CustomerID: "cus_test"}}
	service := application.NewPaymentService(gateway, users, payments, bookings)
	userID := uuid.New()
	otherUserID := uuid.New()
	parkingID := uuid.New()
	bookingID := uuid.New()
	existing := paymentRecord(uuid.New(), otherUserID, parkingID, "pi_existing", entity.PaymentStatusPending, 1600)
	existing.BookingID = &bookingID

	bookings.EXPECT().GetByID(ctx, entity.BookingID(bookingID)).Return(payableBooking(bookingID, userID, parkingID), nil)
	users.EXPECT().GetByID(ctx, entity.UserID(userID)).Return(&entity.User{ID: entity.UserID(userID), Email: "driver@parkly.local"}, nil)
	users.EXPECT().UpdateStripeID(ctx, entity.UserID(userID), "cus_test").Return(nil)
	payments.EXPECT().GetByStripePaymentIntentID(ctx, "pi_existing").Return(existing, nil)

	_, err := service.CreatePayment(ctx, userID, bookingID, "EUR")
	if !errors.Is(err, errs.ErrorInternal) {
		t.Fatalf("expected internal mismatch error, got %v", err)
	}
}

func (s *PaymentApplicationSuite) TestGetPaymentChecksOwnership(t *testing.T) {
	t.Parallel()

	payerID := uuid.New()
	testCases := []struct {
		name       string
		record     *appdto.Payment
		repoErr    error
		callerID   uuid.UUID
		callerRole entity.UserRole
		wantErr    error
	}{
		{
			name:       "payer",
			record:     paymentRecord(uuid.New(), payerID, uuid.New(), "pi_found", entity.PaymentStatusPaid, 100),
			callerID:   payerID,
			callerRole: entity.UserRoleRegular,
		},
		{
			name:       "admin",
			record:     paymentRecord(uuid.New(), payerID, uuid.New(), "pi_found", entity.PaymentStatusPaid, 100),
			callerID:   uuid.New(),
			callerRole: entity.AdminRole,
		},
		{
			name:       "another user",
			record:     paymentRecord(uuid.New(), payerID, uuid.New(), "pi_found", entity.PaymentStatusPaid, 100),
			callerID:   uuid.New(),
			callerRole: entity.UserRoleRegular,
			wantErr:    errs.ErrorNotOwner,
		},
		{
			name:       "parking owner",
			record:     paymentRecord(uuid.New(), payerID, uuid.New(), "pi_found", entity.PaymentStatusPaid, 100),
			callerID:   uuid.New(),
			callerRole: entity.OwnerRole,
			wantErr:    errs.ErrorNotOwner,
		},
		{
			name:       "not found",
			repoErr:    repoerrs.ErrPaymentNotFound,
			callerID:   payerID,
			callerRole: entity.UserRoleRegular,
			wantErr:    errs.ErrorPaymentNotFound,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			ctx := context.Background()
			payments := repomocks.NewMockPaymentRepository(ctrl)
			service := application.NewPaymentService(nil, nil, payments, nil)
			paymentID := uuid.New()
			if testCase.record != nil {
				paymentID = testCase.record.ID
			}

			payments.EXPECT().GetPaymentByID(ctx, paymentID).Return(testCase.record, testCase.repoErr)

			result, err := service.GetPayment(ctx, paymentID, testCase.callerID, string(testCase.callerRole))
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}
			if testCase.wantErr == nil && result.ID != paymentID {
				t.Fatalf("unexpected payment result: %+v", result)
			}

			if testCase.wantErr != nil && result != nil {
				t.Fatalf("expected no payment on error, got %+v", result)
			}
		})
	}
}

func (s *PaymentApplicationSuite) TestRefundBookingPaymentBranches(t *testing.T) {
	testCases := []struct {
		name           string
		payments       func(userID, parkingID, bookingID uuid.UUID) []*appdto.Payment
		intents        func([]*appdto.Payment) map[string]*pkgpayment.PaymentIntentDetails
		wantRefunds    int
		wantStatus     bool
		wantErr        error
		wantUserList   bool
		expectedIntent string
	}{
		{
			name: "paid payment refunds",
			payments: func(userID, parkingID, bookingID uuid.UUID) []*appdto.Payment {
				payment := paymentRecord(uuid.New(), userID, parkingID, "pi_paid", entity.PaymentStatusPaid, 1234)
				payment.BookingID = &bookingID
				return []*appdto.Payment{payment}
			},
			intents: func(payments []*appdto.Payment) map[string]*pkgpayment.PaymentIntentDetails {
				return map[string]*pkgpayment.PaymentIntentDetails{"pi_paid": succeededIntent("pi_paid", 1234)}
			},
			wantRefunds:    1,
			wantStatus:     true,
			expectedIntent: "pi_paid",
		},
		{
			name: "pending verified succeeded payment refunds",
			payments: func(userID, parkingID, bookingID uuid.UUID) []*appdto.Payment {
				payment := paymentRecord(uuid.New(), userID, parkingID, "pi_pending", entity.PaymentStatusPending, 1234)
				payment.BookingID = &bookingID
				return []*appdto.Payment{payment}
			},
			intents: func(payments []*appdto.Payment) map[string]*pkgpayment.PaymentIntentDetails {
				return map[string]*pkgpayment.PaymentIntentDetails{"pi_pending": succeededIntent("pi_pending", 1234)}
			},
			wantRefunds:    1,
			wantStatus:     true,
			expectedIntent: "pi_pending",
		},
		{
			name: "unpaid pending payment is skipped",
			payments: func(userID, parkingID, bookingID uuid.UUID) []*appdto.Payment {
				payment := paymentRecord(uuid.New(), userID, parkingID, "pi_unpaid", entity.PaymentStatusPending, 1234)
				payment.BookingID = &bookingID
				return []*appdto.Payment{payment}
			},
			intents: func(payments []*appdto.Payment) map[string]*pkgpayment.PaymentIntentDetails {
				return map[string]*pkgpayment.PaymentIntentDetails{"pi_unpaid": {IntentID: "pi_unpaid", Status: "requires_payment_method", AmountCents: 1234}}
			},
			wantUserList: true,
		},
		{
			name: "multiple direct active candidates rejected before refund",
			payments: func(userID, parkingID, bookingID uuid.UUID) []*appdto.Payment {
				first := paymentRecord(uuid.New(), userID, parkingID, "pi_first", entity.PaymentStatusPaid, 1234)
				second := paymentRecord(uuid.New(), userID, parkingID, "pi_second", entity.PaymentStatusPaid, 1234)
				first.BookingID = &bookingID
				second.BookingID = &bookingID
				return []*appdto.Payment{first, second}
			},
			intents: func(payments []*appdto.Payment) map[string]*pkgpayment.PaymentIntentDetails {
				return map[string]*pkgpayment.PaymentIntentDetails{
					"pi_first":  succeededIntent("pi_first", 1234),
					"pi_second": succeededIntent("pi_second", 1234),
				}
			},
			wantErr: errs.ErrorInternal,
		},
		{
			name: "already refunded payment is no-op",
			payments: func(userID, parkingID, bookingID uuid.UUID) []*appdto.Payment {
				payment := paymentRecord(uuid.New(), userID, parkingID, "pi_refunded", entity.PaymentStatusRefunded, 1234)
				payment.BookingID = &bookingID
				return []*appdto.Payment{payment}
			},
			intents: func(payments []*appdto.Payment) map[string]*pkgpayment.PaymentIntentDetails {
				return map[string]*pkgpayment.PaymentIntentDetails{}
			},
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			ctx := context.Background()
			payments := repomocks.NewMockPaymentRepository(ctrl)
			userID := uuid.New()
			parkingID := uuid.New()
			bookingID := uuid.New()
			records := testCase.payments(userID, parkingID, bookingID)
			gateway := &paymentGatewayStub{intents: testCase.intents(records)}
			service := application.NewPaymentService(gateway, nil, payments, nil)
			booking := bookingRecord(bookingID, userID, parkingID, 12.34)

			payments.EXPECT().GetByBookingID(ctx, bookingID).Return(records, nil)
			if testCase.wantUserList {
				payments.EXPECT().GetByUserID(ctx, userID).Return(nil, nil)
			}
			if testCase.wantStatus {
				payments.EXPECT().ChangeStatus(ctx, records[0].ID, entity.PaymentStatusRefunded).Return(nil)
			}

			err := service.RefundBookingPayment(ctx, booking)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}
			if len(gateway.refunds) != testCase.wantRefunds {
				t.Fatalf("expected %d refund calls, got %+v", testCase.wantRefunds, gateway.refunds)
			}
			if testCase.expectedIntent != "" && gateway.refunds[0].intentID != testCase.expectedIntent {
				t.Fatalf("expected refund intent %s, got %+v", testCase.expectedIntent, gateway.refunds[0])
			}
		})
	}
}

func (s *PaymentApplicationSuite) TestRefundBookingPaymentFallsBackToUserPayments(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	payments := repomocks.NewMockPaymentRepository(ctrl)
	userID := uuid.New()
	parkingID := uuid.New()
	bookingID := uuid.New()
	intentID := "pi_metadata"
	record := paymentRecordAt(uuid.New(), userID, parkingID, intentID, entity.PaymentStatusPaid, 500, time.Now().Add(time.Minute))
	gateway := &paymentGatewayStub{intents: map[string]*pkgpayment.PaymentIntentDetails{
		intentID: succeededIntentWithMetadata(intentID, 500, map[string]string{testPaymentMetadataBookingID: bookingID.String()}),
	}}
	service := application.NewPaymentService(gateway, nil, payments, nil)

	payments.EXPECT().GetByBookingID(ctx, bookingID).Return(nil, nil)
	payments.EXPECT().GetByUserID(ctx, userID).Return([]*appdto.Payment{record}, nil)
	payments.EXPECT().ChangeStatus(ctx, record.ID, entity.PaymentStatusRefunded).Return(nil)

	err := service.RefundBookingPayment(ctx, bookingRecord(bookingID, userID, parkingID, 5))
	if err != nil {
		t.Fatalf("RefundBookingPayment returned error: %v", err)
	}
	if len(gateway.refunds) != 1 || gateway.refunds[0].intentID != intentID {
		t.Fatalf("unexpected fallback refund calls: %+v", gateway.refunds)
	}
}

func (s *PaymentApplicationSuite) TestRefundBookingPaymentUsesClosestLegacyPaymentAfterBookingCreation(t *testing.T) {
	ctrl := gomock.NewController(t)
	ctx := context.Background()
	payments := repomocks.NewMockPaymentRepository(ctrl)
	userID := uuid.New()
	parkingID := uuid.New()
	bookingID := uuid.New()
	bookingCreatedAt := time.Date(2026, 5, 14, 10, 0, 0, 0, time.UTC)
	closestID := uuid.New()
	laterID := uuid.New()
	closest := paymentRecordAt(closestID, userID, parkingID, "pi_closest", entity.PaymentStatusPaid, 500, bookingCreatedAt.Add(90*time.Second))
	later := paymentRecordAt(laterID, userID, parkingID, "pi_later", entity.PaymentStatusPaid, 500, bookingCreatedAt.Add(8*time.Minute))
	gateway := &paymentGatewayStub{intents: map[string]*pkgpayment.PaymentIntentDetails{
		"pi_closest": succeededIntentWithMetadata("pi_closest", 500, nil),
		"pi_later":   succeededIntentWithMetadata("pi_later", 500, nil),
	}}
	service := application.NewPaymentService(gateway, nil, payments, nil)

	payments.EXPECT().GetByBookingID(ctx, bookingID).Return(nil, nil)
	payments.EXPECT().GetByUserID(ctx, userID).Return([]*appdto.Payment{later, closest}, nil)
	payments.EXPECT().ChangeStatus(ctx, closestID, entity.PaymentStatusRefunded).Return(nil)

	err := service.RefundBookingPayment(ctx, bookingRecordAt(bookingID, userID, parkingID, 5, bookingCreatedAt))
	if err != nil {
		t.Fatalf("RefundBookingPayment returned error: %v", err)
	}
	if len(gateway.refunds) != 1 || gateway.refunds[0].intentID != "pi_closest" {
		t.Fatalf("expected closest legacy intent refund, got %+v", gateway.refunds)
	}
}

func (s *PaymentApplicationSuite) TestRefundBookingPaymentRejectsInvalidCandidates(t *testing.T) {
	testCases := []struct {
		name       string
		booking    func(userID, parkingID, bookingID uuid.UUID) *aggregate.Booking
		payment    func(userID, parkingID, bookingID uuid.UUID) *appdto.Payment
		gateway    func(intentID string) *paymentGatewayStub
		repository bool
		wantErr    error
	}{
		{
			name:    "nil booking",
			booking: func(uuid.UUID, uuid.UUID, uuid.UUID) *aggregate.Booking { return nil },
			wantErr: errs.ErrorValidationFailed,
		},
		{
			name: "zero total",
			booking: func(userID, parkingID, bookingID uuid.UUID) *aggregate.Booking {
				return bookingRecord(bookingID, userID, parkingID, 0)
			},
			wantErr: errs.ErrorValidationFailed,
		},
		{
			name: "paid payment missing intent",
			booking: func(userID, parkingID, bookingID uuid.UUID) *aggregate.Booking {
				return bookingRecord(bookingID, userID, parkingID, 5)
			},
			payment: func(userID, parkingID, bookingID uuid.UUID) *appdto.Payment {
				payment := paymentRecord(uuid.New(), userID, parkingID, "", entity.PaymentStatusPaid, 500)
				payment.StripePaymentIntentID = nil
				payment.BookingID = &bookingID
				return payment
			},
			gateway:    func(string) *paymentGatewayStub { return &paymentGatewayStub{} },
			repository: true,
			wantErr:    errs.ErrorInternal,
		},
		{
			name: "provider amount mismatch",
			booking: func(userID, parkingID, bookingID uuid.UUID) *aggregate.Booking {
				return bookingRecord(bookingID, userID, parkingID, 5)
			},
			payment: func(userID, parkingID, bookingID uuid.UUID) *appdto.Payment {
				payment := paymentRecord(uuid.New(), userID, parkingID, "pi_mismatch", entity.PaymentStatusPaid, 500)
				payment.BookingID = &bookingID
				return payment
			},
			gateway: func(intentID string) *paymentGatewayStub {
				return &paymentGatewayStub{intents: map[string]*pkgpayment.PaymentIntentDetails{intentID: succeededIntent(intentID, 400)}}
			},
			repository: true,
			wantErr:    errs.ErrorInternal,
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			ctx := context.Background()
			payments := repomocks.NewMockPaymentRepository(ctrl)
			userID := uuid.New()
			parkingID := uuid.New()
			bookingID := uuid.New()
			booking := testCase.booking(userID, parkingID, bookingID)
			var gateway *paymentGatewayStub
			if testCase.gateway != nil {
				gateway = testCase.gateway("pi_mismatch")
			}
			if testCase.repository {
				payment := testCase.payment(userID, parkingID, bookingID)
				if payment.StripePaymentIntentID != nil {
					gateway = testCase.gateway(*payment.StripePaymentIntentID)
				}
				payments.EXPECT().GetByBookingID(ctx, bookingID).Return([]*appdto.Payment{payment}, nil)
			}

			service := application.NewPaymentService(gateway, nil, payments, nil)
			err := service.RefundBookingPayment(ctx, booking)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}
		})
	}
}

func (s *PaymentApplicationSuite) TestHandleWebhookEventUpdatesPaymentStatus(t *testing.T) {
	testCases := []struct {
		name       string
		eventType  string
		from       entity.PaymentStatus
		wantStatus entity.PaymentStatus
	}{
		{name: "succeeded", eventType: stripepkg.EventPaymentIntentSucceeded, from: entity.PaymentStatusPending, wantStatus: entity.PaymentStatusPaid},
		{name: "failed", eventType: stripepkg.EventPaymentIntentPaymentFailed, from: entity.PaymentStatusPending, wantStatus: entity.PaymentStatusFailed},
		{name: "cancelled", eventType: stripepkg.EventPaymentIntentCanceled, from: entity.PaymentStatusPending, wantStatus: entity.PaymentStatusCancelled},
		{name: "succeeded after a declined card", eventType: stripepkg.EventPaymentIntentSucceeded, from: entity.PaymentStatusFailed, wantStatus: entity.PaymentStatusPaid},
		{name: "cancelled after a declined card", eventType: stripepkg.EventPaymentIntentCanceled, from: entity.PaymentStatusFailed, wantStatus: entity.PaymentStatusCancelled},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			ctx := context.Background()
			payments := repomocks.NewMockPaymentRepository(ctrl)
			paymentID := uuid.New()
			event := &pkgpayment.WebhookEvent{ID: uuid.NewString(), Type: testCase.eventType, IntentID: "pi_webhook"}
			gateway := &paymentGatewayStub{webhookEvent: event}
			service := application.NewPaymentService(gateway, nil, payments, nil)
			record := paymentRecord(paymentID, uuid.New(), uuid.New(), event.IntentID, testCase.from, 100)

			payments.EXPECT().GetEvent(ctx, event.ID).Return(false, nil)
			payments.EXPECT().AddEvent(ctx, event.Type, event.ID).Return(nil)
			payments.EXPECT().GetByStripePaymentIntentID(ctx, event.IntentID).Return(record, nil)
			payments.EXPECT().ChangeUnsettledStatus(ctx, paymentID, testCase.wantStatus).Return(nil)

			if err := service.HandleWebhookEvent(ctx, []byte("payload"), "signature"); err != nil {
				t.Fatalf("HandleWebhookEvent returned error: %v", err)
			}
		})
	}
}

func (s *PaymentApplicationSuite) TestHandleWebhookEventSkipsDuplicateOrUnlinkedEvents(t *testing.T) {
	testCases := []struct {
		name          string
		event         *pkgpayment.WebhookEvent
		seen          bool
		intentLookup  bool
		intentErr     error
		expectedError error
	}{
		{name: "duplicate", event: &pkgpayment.WebhookEvent{ID: "evt_duplicate", Type: stripepkg.EventPaymentIntentSucceeded, IntentID: "pi_seen"}, seen: true},
		{name: "no intent", event: &pkgpayment.WebhookEvent{ID: "evt_no_intent", Type: "unhandled"}},
		{name: "missing payment is ignored", event: &pkgpayment.WebhookEvent{ID: "evt_missing", Type: stripepkg.EventPaymentIntentSucceeded, IntentID: "pi_missing"}, intentLookup: true, intentErr: repoerrs.ErrPaymentNotFound},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			ctx := context.Background()
			payments := repomocks.NewMockPaymentRepository(ctrl)
			gateway := &paymentGatewayStub{webhookEvent: testCase.event}
			service := application.NewPaymentService(gateway, nil, payments, nil)

			payments.EXPECT().GetEvent(ctx, testCase.event.ID).Return(testCase.seen, nil)
			if !testCase.seen {
				payments.EXPECT().AddEvent(ctx, testCase.event.Type, testCase.event.ID).Return(nil)
			}
			if testCase.intentLookup {
				payments.EXPECT().GetByStripePaymentIntentID(ctx, testCase.event.IntentID).Return(nil, testCase.intentErr)
			}

			err := service.HandleWebhookEvent(ctx, []byte("payload"), "signature")
			if !errors.Is(err, testCase.expectedError) {
				t.Fatalf("expected error %v, got %v", testCase.expectedError, err)
			}
		})
	}
}

func (s *PaymentApplicationSuite) TestHandleWebhookEventErrorBranches(t *testing.T) {
	testCases := []struct {
		name       string
		gatewayErr error
		getErr     error
		addErr     error
		event      *pkgpayment.WebhookEvent
		wantErr    error
	}{
		{name: "invalid signature", gatewayErr: errors.New("bad signature"), wantErr: errs.ErrorValidationFailed},
		{name: "dedup read failure", event: &pkgpayment.WebhookEvent{ID: "evt_read", Type: stripepkg.EventPaymentIntentSucceeded}, getErr: errors.New("redis down"), wantErr: errs.ErrorInternal},
		{name: "event record failure", event: &pkgpayment.WebhookEvent{ID: "evt_add", Type: stripepkg.EventPaymentIntentSucceeded}, addErr: errors.New("db down"), wantErr: errs.ErrorInternal},
		{name: "unknown event type with payment", event: &pkgpayment.WebhookEvent{ID: "evt_unknown", Type: "unknown", IntentID: "pi_unknown"}},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			ctx := context.Background()
			payments := repomocks.NewMockPaymentRepository(ctrl)
			gateway := &paymentGatewayStub{webhookEvent: testCase.event, webhookErr: testCase.gatewayErr}
			service := application.NewPaymentService(gateway, nil, payments, nil)

			if testCase.gatewayErr == nil {
				payments.EXPECT().GetEvent(ctx, testCase.event.ID).Return(false, testCase.getErr)
				if testCase.getErr == nil {
					payments.EXPECT().AddEvent(ctx, testCase.event.Type, testCase.event.ID).Return(testCase.addErr)
				}
			}

			err := service.HandleWebhookEvent(ctx, []byte("payload"), "signature")
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}
		})
	}
}

func paymentRecord(id, userID, parkingID uuid.UUID, intentID string, status entity.PaymentStatus, amountCents int64) *appdto.Payment {
	return paymentRecordAt(id, userID, parkingID, intentID, status, amountCents, time.Now())
}

func paymentRecordAt(id, userID, parkingID uuid.UUID, intentID string, status entity.PaymentStatus, amountCents int64, createdAt time.Time) *appdto.Payment {
	return &appdto.Payment{
		ID:                    id,
		UserID:                userID,
		SpotID:                &parkingID,
		Status:                string(status),
		StripePaymentIntentID: &intentID,
		PriceCents:            amountCents,
		CreatedAt:             createdAt,
	}
}

func bookingRecord(id, userID, parkingID uuid.UUID, totalPrice float64) *aggregate.Booking {
	return bookingRecordAt(id, userID, parkingID, totalPrice, time.Now().Add(-time.Minute))
}

func bookingRecordAt(id, userID, parkingID uuid.UUID, totalPrice float64, createdAt time.Time) *aggregate.Booking {
	return &aggregate.Booking{
		ID:         entity.BookingID(id),
		UserID:     entity.UserID(userID),
		ParkingID:  entity.ParkingID(parkingID),
		TotalPrice: totalPrice,
		CreatedAt:  createdAt,
	}
}

func succeededIntent(intentID string, amountCents int64) *pkgpayment.PaymentIntentDetails {
	return &pkgpayment.PaymentIntentDetails{
		IntentID:            intentID,
		Status:              pkgpayment.PaymentIntentStatusSucceeded,
		AmountCents:         amountCents,
		AmountReceivedCents: amountCents,
	}
}

func succeededIntentWithMetadata(intentID string, amountCents int64, metadata map[string]string) *pkgpayment.PaymentIntentDetails {
	intent := succeededIntent(intentID, amountCents)
	intent.Metadata = metadata
	return intent
}

// An event that couldn't be applied must not be recorded, or it is skipped when Stripe sends it again.
func TestPayment_WebhookEventIsAppliedOnResendAfterFailure(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		lookupErr error
		changeErr error
	}{
		{name: "payment lookup failed", lookupErr: errors.New("db down"), changeErr: nil},
		{name: "status change failed", lookupErr: nil, changeErr: errors.New("db down")},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			event := &pkgpayment.WebhookEvent{ID: "evt_resent", Type: stripepkg.EventPaymentIntentSucceeded, IntentID: "pi_resent"}
			payments := repomocks.NewMockPaymentRepository(gomock.NewController(t))
			service := application.NewPaymentService(&paymentGatewayStub{webhookEvent: event}, nil, payments, nil)
			record := paymentRecord(uuid.New(), uuid.New(), uuid.New(), event.IntentID, entity.PaymentStatusPending, 100)
			lookupErr, changeErr := testCase.lookupErr, testCase.changeErr
			recorded := 0

			payments.EXPECT().GetEvent(gomock.Any(), event.ID).
				DoAndReturn(func(context.Context, string) (bool, error) { return recorded > 0, nil }).AnyTimes()
			payments.EXPECT().AddEvent(gomock.Any(), event.Type, event.ID).
				DoAndReturn(func(context.Context, string, string) error {
					recorded++

					return nil
				}).AnyTimes()
			payments.EXPECT().GetByStripePaymentIntentID(gomock.Any(), event.IntentID).
				DoAndReturn(func(context.Context, string) (*appdto.Payment, error) { return record, lookupErr }).AnyTimes()
			payments.EXPECT().ChangeUnsettledStatus(gomock.Any(), record.ID, entity.PaymentStatusPaid).
				DoAndReturn(func(_ context.Context, _ uuid.UUID, status entity.PaymentStatus) error {
					if changeErr == nil {
						record.Status = string(status)
					}

					return changeErr
				}).AnyTimes()

			if err := service.HandleWebhookEvent(t.Context(), nil, "sig"); !errors.Is(err, errs.ErrorInternal) || recorded != 0 {
				t.Fatalf("expected an internal error and no recorded event, got %v and %d recorded", err, recorded)
			}

			lookupErr, changeErr = nil, nil

			err := service.HandleWebhookEvent(t.Context(), nil, "sig")
			if err != nil || record.Status != string(entity.PaymentStatusPaid) || recorded != 1 {
				t.Fatalf("resent event = %v, payment status %s, recorded %d times", err, record.Status, recorded)
			}
		})
	}
}

// Stripe doesn't guarantee the order of events.
func TestPayment_LateWebhookEventDoesNotChangeSettledPayment(t *testing.T) {
	t.Parallel()

	settled := []entity.PaymentStatus{
		entity.PaymentStatusPaid, entity.PaymentStatusRefunded, entity.PaymentStatusCancelled,
	}
	eventTypes := []string{
		stripepkg.EventPaymentIntentSucceeded, stripepkg.EventPaymentIntentPaymentFailed, stripepkg.EventPaymentIntentCanceled,
	}

	for _, status := range settled {
		for _, eventType := range eventTypes {
			t.Run(string(status)+" then "+eventType, func(t *testing.T) {
				t.Parallel()

				event := &pkgpayment.WebhookEvent{ID: "evt_late", Type: eventType, IntentID: "pi_settled"}
				payments := repomocks.NewMockPaymentRepository(gomock.NewController(t))
				service := application.NewPaymentService(&paymentGatewayStub{webhookEvent: event}, nil, payments, nil)
				record := paymentRecord(uuid.New(), uuid.New(), uuid.New(), event.IntentID, status, 100)

				// No status change is expected; the event still counts as handled.
				payments.EXPECT().GetEvent(gomock.Any(), event.ID).Return(false, nil)
				payments.EXPECT().GetByStripePaymentIntentID(gomock.Any(), event.IntentID).Return(record, nil)
				payments.EXPECT().AddEvent(gomock.Any(), event.Type, event.ID).Return(nil)

				if err := service.HandleWebhookEvent(t.Context(), nil, "sig"); err != nil {
					t.Fatalf("HandleWebhookEvent returned error: %v", err)
				}
			})
		}
	}
}

// The refund job only asks about bookings with a paid payment, so finding nothing to refund must not
// pass for a refund.
func TestPayment_RefundOwedPaymentFailsWhenNoPaymentMatches(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	payments := repomocks.NewMockPaymentRepository(ctrl)
	gateway := &paymentGatewayStub{}
	service := application.NewPaymentService(gateway, nil, payments, nil)
	booking := bookingRecord(uuid.New(), uuid.New(), uuid.New(), 16)
	otherAmount := paymentRecord(uuid.New(), booking.UserID.UUID(), booking.ParkingID.UUID(), "pi_other_amount", entity.PaymentStatusPaid, 1700)

	payments.EXPECT().GetByBookingID(gomock.Any(), booking.ID.UUID()).Return([]*appdto.Payment{otherAmount}, nil)
	payments.EXPECT().GetByUserID(gomock.Any(), booking.UserID.UUID()).Return([]*appdto.Payment{otherAmount}, nil)

	if err := service.RefundOwedPayment(t.Context(), booking); !errors.Is(err, errs.ErrorInternal) || len(gateway.refunds) != 0 {
		t.Fatalf("expected an internal error and no refund, got %v and %+v", err, gateway.refunds)
	}
}
