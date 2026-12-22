// Package stripe is the Stripe implementation of payment.Service.
package stripe

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/stripe/stripe-go/v85/webhook"

	stripelib "github.com/stripe/stripe-go/v85"

	"github.com/estmaxime/parkly/services/booking-payment/internal/payment"
)

// Client calls Stripe's API and verifies its webhook events.
type Client struct {
	c   *stripelib.Client
	cfg *Config
}

// NewClient returns a Client for the keys in config that makes its requests with httpClient.
// It makes none yet.
func NewClient(config *Config, httpClient *http.Client) *Client {
	backends := stripelib.NewBackendsWithConfig(&stripelib.BackendConfig{ //nolint:exhaustruct // the library's defaults
		HTTPClient: httpClient,
		// Every error is returned, and whoever handles it logs it. The library would print it as well.
		LeveledLogger: &stripelib.LeveledLogger{Level: stripelib.LevelNull},
	})

	return &Client{c: stripelib.NewClient(config.SecretKey, stripelib.WithBackends(backends)), cfg: config}
}

// CreateCustomer creates the Stripe customer of a user, once per user ID.
func (c *Client) CreateCustomer(ctx context.Context, email, userID string) (string, error) {
	params := &stripelib.CustomerCreateParams{ //nolint:exhaustruct // Stripe's optional parameters stay unset
		Email:    stripelib.String(email),
		Metadata: map[string]string{"user_id": userID},
	}
	params.IdempotencyKey = stripelib.String("customer-create-" + userID)

	customer, err := c.c.V1Customers.Create(ctx, params)
	if err != nil {
		return "", fmt.Errorf("stripe: create customer: %w", err)
	}

	return customer.ID, nil
}

// CreatePaymentIntent creates a PaymentIntent for the customer and an
// ephemeral key that lets the app's PaymentSheet show the customer's cards.
func (c *Client) CreatePaymentIntent(
	ctx context.Context, customerID string, amountCents int64, currency string, options *payment.CreatePaymentIntentOptions,
) (*payment.CreatePaymentResult, error) {
	params := &stripelib.PaymentIntentCreateParams{ //nolint:exhaustruct // Stripe's optional parameters stay unset
		Amount:   stripelib.Int64(amountCents),
		Currency: stripelib.String(currency),
		Customer: stripelib.String(customerID),
		AutomaticPaymentMethods: &stripelib.PaymentIntentCreateAutomaticPaymentMethodsParams{
			Enabled:        stripelib.Bool(true),
			AllowRedirects: stripelib.String("never"),
		},
	}

	if options != nil {
		params.Metadata = options.Metadata
		if options.IdempotencyKey != "" {
			params.IdempotencyKey = stripelib.String(options.IdempotencyKey)
		}
	}

	intent, err := c.c.V1PaymentIntents.Create(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("stripe: create payment intent: %w", err)
	}

	keyParams := &stripelib.EphemeralKeyCreateParams{ //nolint:exhaustruct // Stripe's optional parameters stay unset
		Customer:      stripelib.String(customerID),
		StripeVersion: stripelib.String(stripelib.APIVersion),
	}

	ephemeralKey, err := c.c.V1EphemeralKeys.Create(ctx, keyParams)
	if err != nil {
		return nil, fmt.Errorf("stripe: create ephemeral key: %w", err)
	}

	return &payment.CreatePaymentResult{
		IntentID:     intent.ID,
		ClientSecret: intent.ClientSecret,
		EphemeralKey: ephemeralKey.Secret,
		CustomerID:   customerID,
	}, nil
}

// GetPaymentIntent reads a PaymentIntent.
func (c *Client) GetPaymentIntent(ctx context.Context, paymentIntentID string) (*payment.PaymentIntentDetails, error) {
	params := &stripelib.PaymentIntentRetrieveParams{} //nolint:exhaustruct // no parameters

	intent, err := c.c.V1PaymentIntents.Retrieve(ctx, paymentIntentID, params)
	if err != nil {
		return nil, fmt.Errorf("stripe: retrieve payment intent: %w", err)
	}

	return &payment.PaymentIntentDetails{
		IntentID:            intent.ID,
		Metadata:            intent.Metadata,
		Status:              string(intent.Status),
		AmountCents:         intent.Amount,
		AmountReceivedCents: intent.AmountReceived,
	}, nil
}

// RefundPaymentIntent refunds amountCents of a PaymentIntent, once per idempotency key.
// Stripe forgets a key after a day or so, and a payment can be refunded from its dashboard,
// so a PaymentIntent that is fully refunded already is a success, with no RefundID.
func (c *Client) RefundPaymentIntent(
	ctx context.Context, paymentIntentID string, amountCents int64, idempotencyKey string,
) (*payment.RefundPaymentResult, error) {
	params := &stripelib.RefundCreateParams{ //nolint:exhaustruct // Stripe's optional parameters stay unset
		Amount:        stripelib.Int64(amountCents),
		PaymentIntent: stripelib.String(paymentIntentID),
		Reason:        stripelib.String(string(stripelib.RefundReasonRequestedByCustomer)),
	}
	params.IdempotencyKey = stripelib.String(idempotencyKey)

	refund, err := c.c.V1Refunds.Create(ctx, params)

	var stripeErr *stripelib.Error
	if errors.As(err, &stripeErr) && stripeErr.Code == stripelib.ErrorCodeChargeAlreadyRefunded {
		return &payment.RefundPaymentResult{RefundID: ""}, nil
	}

	if err != nil {
		return nil, fmt.Errorf("stripe: refund payment intent: %w", err)
	}

	return &payment.RefundPaymentResult{RefundID: refund.ID}, nil
}

// ParseWebhookEvent checks the Stripe-Signature header (HMAC-SHA256 of
// "<t>.<payload>" with the webhook secret, at most five minutes old) and
// returns the event. It makes no request.
func (c *Client) ParseWebhookEvent(payload []byte, signature string) (*payment.WebhookEvent, error) {
	event, err := webhook.ConstructEventWithOptions(payload, signature, c.cfg.WebhookSecret,
		webhook.ConstructEventOptions{IgnoreAPIVersionMismatch: true}) //nolint:exhaustruct // default tolerance
	if err != nil {
		return nil, fmt.Errorf("stripe: construct webhook event: %w", err)
	}

	result := &payment.WebhookEvent{ID: event.ID, Type: string(event.Type), IntentID: ""}

	if strings.HasPrefix(string(event.Type), "payment_intent.") {
		if result.IntentID, err = intentID(event); err != nil {
			return nil, fmt.Errorf("stripe: get intent id from webhook event: %w", err)
		}
	}

	return result, nil
}
