package server_test

import (
	"context"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/httpserver"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/payment/stripe"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/transport/http/handler"
	"github.com/estmaxime/parkly/services/booking-payment/internal/transport/http/server"
	handlermocks "github.com/estmaxime/parkly/services/booking-payment/mocks/handler"
	repomocks "github.com/estmaxime/parkly/services/booking-payment/mocks/repository"
)

// webhookFixture serves the webhook through the real PaymentService and Stripe
// client, configured with a webhook secret generated for the test. Only the
// repositories are mocks; nothing calls Stripe.
type webhookFixture struct {
	e        *echo.Echo
	payments *repomocks.MockPaymentRepository
	bookings *repomocks.MockPaymentBookingReader
	events   *repomocks.MockEventPublisher
	secret   string
}

// fakeTx runs a "transaction" without a database.
type fakeTx struct{}

func (fakeTx) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error { return fn(ctx) }

func newWebhookFixture(t *testing.T) webhookFixture {
	t.Helper()

	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	verifier, err := auth.NewVerifier("parkly", map[string]ed25519.PublicKey{"k1": pub})
	if err != nil {
		t.Fatalf("NewVerifier: %v", err)
	}

	raw := make([]byte, 24)
	if _, err = rand.Read(raw); err != nil {
		t.Fatalf("generate webhook secret: %v", err)
	}

	secret := "whsec_" + hex.EncodeToString(raw)
	ctrl := gomock.NewController(t)
	payments := repomocks.NewMockPaymentRepository(ctrl)
	bookings, events := repomocks.NewMockPaymentBookingReader(ctrl), repomocks.NewMockEventPublisher(ctrl)

	paymentService := service.NewPaymentService(
		fakeTx{},
		events,
		stripe.NewClient(&stripe.Config{SecretKey: "sk_test_not_used", WebhookSecret: secret}, http.DefaultClient),
		payments,
		repomocks.NewMockStripeCustomerRepository(ctrl),
		repomocks.NewMockUserService(ctrl),
		bookings,
	)

	cfg := httpserver.Config{
		Host: "127.0.0.1", Port: "0", RWTimeout: time.Second, IdleTimeout: time.Second, BodyLimit: "64K",
		CORS: httpserver.CORSConfig{
			AllowedOrigins: []string{"*"}, AllowedMethods: []string{"POST"}, AllowedHeaders: []string{"Authorization"},
			ExposedHeaders: []string{"X-Request-ID"}, AllowCredentials: false, MaxAgeSeconds: 0,
		},
	}

	h := handler.New(handlermocks.NewMockBookingService(ctrl), paymentService)

	e, err := server.New(cfg, zap.NewNop(), verifier, h)
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	return webhookFixture{e: e, payments: payments, bookings: bookings, events: events, secret: secret}
}

// sign returns a Stripe-Signature header for payload: HMAC-SHA256 with the
// secret over "<t>.<payload>".
func sign(secret, payload string, at time.Time) string {
	ts := strconv.FormatInt(at.Unix(), 10)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(ts + "." + payload))

	return "t=" + ts + ",v1=" + hex.EncodeToString(mac.Sum(nil))
}

func (f webhookFixture) post(t *testing.T, payload, signature string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, server.StripeWebhookPath, strings.NewReader(payload))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

	if signature != "" {
		req.Header.Set("Stripe-Signature", signature)
	}

	rec := httptest.NewRecorder()
	f.e.ServeHTTP(rec, req)

	return rec
}

func eventPayload(eventID, eventType, intentID string) string {
	return `{"id":"` + eventID + `","object":"event","api_version":"2020-08-27","created":1766300000,` +
		`"livemode":false,"pending_webhooks":1,"type":"` + eventType + `",` +
		`"data":{"object":{"id":"` + intentID + `","object":"payment_intent","amount":1600,"currency":"eur"}}}`
}

func pendingPayment(intentID string) *dto.Payment {
	bookingID := uuid.New()

	return &dto.Payment{
		ID: uuid.New(), UserID: uuid.New(), ParkingID: nil, BookingID: &bookingID, Status: entity.PaymentStatusPending,
		StripePaymentIntentID: &intentID, Amount: entity.Money{AmountCents: 1600, Currency: "EUR"}, CreatedAt: time.Now().UTC(),
	}
}

func TestStripeWebhook(t *testing.T) {
	t.Parallel()

	t.Run("a validly signed event marks the payment paid, publishes the booking and is recorded", func(t *testing.T) {
		t.Parallel()

		f := newWebhookFixture(t)
		payload := eventPayload("evt_test_paid", "payment_intent.succeeded", "pi_test_paid")
		record := pendingPayment("pi_test_paid")
		start := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
		booking := &aggregate.Booking{
			ID: entity.BookingID(*record.BookingID), Status: entity.BookingStatusPending, StartTime: start,
		}

		gomock.InOrder(
			f.payments.EXPECT().GetEvent(gomock.Any(), "evt_test_paid").Return(false, nil),
			f.payments.EXPECT().GetByStripePaymentIntentID(gomock.Any(), "pi_test_paid").Return(record, nil),
			f.payments.EXPECT().ChangeUnsettledStatus(gomock.Any(), record.ID, entity.PaymentStatusPaid).Return(true, nil),
			f.bookings.EXPECT().GetByID(gomock.Any(), booking.ID).Return(booking, nil),
			f.events.EXPECT().BookingRequested(gomock.Any(), booking, start.Add(-2*time.Hour)).Return(nil),
			f.payments.EXPECT().AddEvent(gomock.Any(), "payment_intent.succeeded", "evt_test_paid").Return(nil),
		)

		expectStatus(t, f.post(t, payload, sign(f.secret, payload, time.Now())), http.StatusOK)
	})

	t.Run("a replayed event is acknowledged and not applied again", func(t *testing.T) {
		t.Parallel()

		f := newWebhookFixture(t)
		payload := eventPayload("evt_test_seen", "payment_intent.succeeded", "pi_test_seen")

		f.payments.EXPECT().GetEvent(gomock.Any(), "evt_test_seen").Return(true, nil)

		expectStatus(t, f.post(t, payload, sign(f.secret, payload, time.Now())), http.StatusOK)
	})

	t.Run("a late failure event doesn't undo a paid payment", func(t *testing.T) {
		t.Parallel()

		f := newWebhookFixture(t)
		payload := eventPayload("evt_test_late", "payment_intent.payment_failed", "pi_test_late")
		record := pendingPayment("pi_test_late")
		record.Status = entity.PaymentStatusPaid

		gomock.InOrder(
			f.payments.EXPECT().GetEvent(gomock.Any(), "evt_test_late").Return(false, nil),
			f.payments.EXPECT().GetByStripePaymentIntentID(gomock.Any(), "pi_test_late").Return(record, nil),
			f.payments.EXPECT().AddEvent(gomock.Any(), "payment_intent.payment_failed", "evt_test_late").Return(nil),
		)

		expectStatus(t, f.post(t, payload, sign(f.secret, payload, time.Now())), http.StatusOK)
	})

	t.Run("an event that fails to apply is not recorded, so Stripe sends it again", func(t *testing.T) {
		t.Parallel()

		f := newWebhookFixture(t)
		payload := eventPayload("evt_test_retry", "payment_intent.succeeded", "pi_test_retry")
		record := pendingPayment("pi_test_retry")

		gomock.InOrder(
			f.payments.EXPECT().GetEvent(gomock.Any(), "evt_test_retry").Return(false, nil),
			f.payments.EXPECT().GetByStripePaymentIntentID(gomock.Any(), "pi_test_retry").Return(record, nil),
			f.payments.EXPECT().ChangeUnsettledStatus(gomock.Any(), record.ID, entity.PaymentStatusPaid).Return(false, errTestDB),
		)

		expectProblem(t, f.post(t, payload, sign(f.secret, payload, time.Now())), http.StatusInternalServerError)
	})

	for name, signature := range map[string]func(f webhookFixture, payload string) string{
		"signed with another secret": func(_ webhookFixture, payload string) string {
			return sign("whsec_someone_else", payload, time.Now())
		},
		"signed over another body": func(f webhookFixture, _ string) string {
			return sign(f.secret, eventPayload("evt_test_other", "payment_intent.succeeded", "pi_test_other"), time.Now())
		},
		"signed too long ago": func(f webhookFixture, payload string) string {
			return sign(f.secret, payload, time.Now().Add(-time.Hour))
		},
		"without a signature":      func(webhookFixture, string) string { return "" },
		"with a garbled signature": func(webhookFixture, string) string { return "t=abc,v1=zz" },
	} {
		t.Run("400 for an event "+name, func(t *testing.T) {
			t.Parallel()

			f := newWebhookFixture(t) // no repository call is expected
			payload := eventPayload("evt_test_bad", "payment_intent.succeeded", "pi_test_bad")

			expectProblem(t, f.post(t, payload, signature(f, payload)), http.StatusBadRequest)
		})
	}

	t.Run("400 for a signed body that isn't an event", func(t *testing.T) {
		t.Parallel()

		f := newWebhookFixture(t)
		payload := `not json`

		expectProblem(t, f.post(t, payload, sign(f.secret, payload, time.Now())), http.StatusBadRequest)
	})
}

var errTestDB = errors.New("connection reset")
