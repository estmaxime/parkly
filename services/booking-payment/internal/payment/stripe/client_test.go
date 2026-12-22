package stripe_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/estmaxime/parkly/services/booking-payment/internal/payment/stripe"
)

// roundTripper answers requests without a network.
type roundTripper func(r *http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// newClient returns a Client whose requests all get this answer instead of reaching Stripe.
func newClient(t *testing.T, status int, body string) *stripe.Client {
	t.Helper()

	transport := roundTripper(func(r *http.Request) (*http.Response, error) {
		rec := httptest.NewRecorder()
		rec.Header().Set("Content-Type", "application/json")
		rec.WriteHeader(status)

		if _, err := rec.WriteString(body); err != nil {
			t.Errorf("write the answer: %v", err)
		}

		answer := rec.Result()
		answer.Request = r

		return answer, nil
	})

	return stripe.NewClient(&stripe.Config{SecretKey: "sk_test_none", WebhookSecret: "whsec_none"},
		&http.Client{Transport: transport})
}

func TestRefundPaymentIntent(t *testing.T) {
	t.Parallel()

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
			t.Parallel()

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
