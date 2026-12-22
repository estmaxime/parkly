package stripe_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	stripelib "github.com/stripe/stripe-go/v85"

	"github.com/estmaxime/parkly/services/booking-payment/internal/payment/stripe"
)

// newClient returns a Client whose requests all get this answer instead of reaching Stripe. The
// library's backend is a global, so tests that use it can't run in parallel.
func newClient(t *testing.T, status int, body string) *stripe.Client {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)

		if _, err := w.Write([]byte(body)); err != nil {
			t.Errorf("write the answer: %v", err)
		}
	}))
	t.Cleanup(srv.Close)

	previous := stripelib.GetBackend(stripelib.APIBackend)

	t.Cleanup(func() { stripelib.SetBackend(stripelib.APIBackend, previous) })
	stripelib.SetBackend(stripelib.APIBackend, stripelib.GetBackendWithConfig(stripelib.APIBackend, &stripelib.BackendConfig{
		URL: stripelib.String(srv.URL), MaxNetworkRetries: stripelib.Int64(0), LeveledLogger: &stripelib.LeveledLogger{},
	}))

	return stripe.NewClient(&stripe.Config{SecretKey: "sk_test_none", WebhookSecret: "whsec_none"})
}

//nolint:paralleltest // see newClient
func TestRefundPaymentIntent(t *testing.T) {
	for name, tc := range map[string]struct {
		status   int
		body     string
		refundID string
		fails    bool
	}{
		"a refund": {
			status: http.StatusOK, body: `{"id":"re_1","object":"refund"}`, refundID: "re_1", fails: false,
		},
		"a payment that is refunded already is a success": {
			status: http.StatusBadRequest, refundID: "", fails: false,
			body: `{"error":{"type":"invalid_request_error","code":"charge_already_refunded","message":"already refunded"}}`,
		},
		"any other refusal is an error": {
			status: http.StatusBadRequest, refundID: "", fails: true,
			body: `{"error":{"type":"invalid_request_error","code":"charge_disputed","message":"disputed"}}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			result, err := newClient(t, tc.status, tc.body).RefundPaymentIntent(t.Context(), "pi_1", 1600, "key")
			if (err != nil) != tc.fails {
				t.Fatalf("unexpected error: %v", err)
			}

			if err == nil && result.RefundID != tc.refundID {
				t.Fatalf("expected refund %q, got %q", tc.refundID, result.RefundID)
			}
		})
	}
}
