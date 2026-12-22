// Package payment holds the types of the payment gateway the service takes
// payments through (service.PaymentGateway). Its only implementation is the
// Stripe client in payment/stripe.
package payment

// PaymentIntentStatusSucceeded is the status of a PaymentIntent that was paid.
const PaymentIntentStatusSucceeded = "succeeded"

// The PaymentIntent events the service applies (see service.HandleWebhookEvent).
const (
	EventPaymentIntentSucceeded     = "payment_intent.succeeded"
	EventPaymentIntentPaymentFailed = "payment_intent.payment_failed"
	EventPaymentIntentCanceled      = "payment_intent.canceled"
)

// CreatePaymentResult is what the app's PaymentSheet needs to pay a PaymentIntent.
type CreatePaymentResult struct {
	IntentID     string
	ClientSecret string
	EphemeralKey string
	CustomerID   string
}

// CreatePaymentIntentOptions are the optional settings of a new PaymentIntent.
type CreatePaymentIntentOptions struct {
	// IdempotencyKey makes Stripe return the same PaymentIntent for the same key
	// (for 24 hours).
	IdempotencyKey string
	Metadata       map[string]string
}

// RefundPaymentResult is a refund the gateway made. RefundID is empty when the
// payment was refunded already.
type RefundPaymentResult struct {
	RefundID string
}

// PaymentIntentDetails is a PaymentIntent as the gateway reports it.
type PaymentIntentDetails struct {
	IntentID            string
	Metadata            map[string]string
	Status              string
	AmountCents         int64
	AmountReceivedCents int64
}

// WebhookEvent is a verified event the gateway sent. IntentID is set for
// PaymentIntent events.
type WebhookEvent struct {
	ID       string
	Type     string
	IntentID string
}
