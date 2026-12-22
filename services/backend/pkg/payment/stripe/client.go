package stripe

import (
	"context"
	"errors"
	"fmt"
	"strings"

	pkgpayment "github.com/estmaxime/parkly/pkg/payment"
	stripelib "github.com/stripe/stripe-go/v85"
	"github.com/stripe/stripe-go/v85/webhook"
)

var _ pkgpayment.Service = (*Client)(nil)

type Client struct {
	c   *stripelib.Client
	cfg *Config
}

func NewClient(_ context.Context, config *Config) *Client {
	sc := stripelib.NewClient(config.SecretKey)
	return &Client{c: sc, cfg: config}
}

func (c *Client) TestConnection(ctx context.Context) error {
	listCustomers := c.c.V1Customers.List(ctx, &stripelib.CustomerListParams{})
	return listCustomers.Err()
}

func (c *Client) CreateCustomer(ctx context.Context, email, userID string) (string, error) {
	params := &stripelib.CustomerCreateParams{
		Email: stripelib.String(email),
		Metadata: map[string]string{
			"user_id": userID,
		},
	}
	params.IdempotencyKey = stripelib.String("customer-create-" + userID)

	cust, err := c.c.V1Customers.Create(ctx, params)
	if err != nil {
		return "", fmt.Errorf("stripe: create customer: %w", err)
	}
	return cust.ID, nil
}

func (c *Client) CreatePaymentIntent(ctx context.Context, customerID string, amountCents int64, currency string, options *pkgpayment.CreatePaymentIntentOptions) (*pkgpayment.CreatePaymentResult, error) {
	params := &stripelib.PaymentIntentCreateParams{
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

	ephKey, err := c.c.V1EphemeralKeys.Create(ctx, &stripelib.EphemeralKeyCreateParams{
		Customer:      stripelib.String(customerID),
		StripeVersion: stripelib.String(stripelib.APIVersion),
	})
	if err != nil {
		return nil, fmt.Errorf("stripe: create ephemeral key: %w", err)
	}

	return &pkgpayment.CreatePaymentResult{
		IntentID:     intent.ID,
		ClientSecret: intent.ClientSecret,
		EphemeralKey: ephKey.Secret,
		CustomerID:   customerID,
	}, nil
}

func (c *Client) GetPaymentIntent(ctx context.Context, paymentIntentID string) (*pkgpayment.PaymentIntentDetails, error) {
	intent, err := c.c.V1PaymentIntents.Retrieve(ctx, paymentIntentID, &stripelib.PaymentIntentRetrieveParams{})
	if err != nil {
		return nil, fmt.Errorf("stripe: retrieve payment intent: %w", err)
	}

	return &pkgpayment.PaymentIntentDetails{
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
func (c *Client) RefundPaymentIntent(ctx context.Context, paymentIntentID string, amountCents int64, idempotencyKey string) (*pkgpayment.RefundPaymentResult, error) {
	params := &stripelib.RefundCreateParams{
		Amount:        stripelib.Int64(amountCents),
		PaymentIntent: stripelib.String(paymentIntentID),
		Reason:        stripelib.String(string(stripelib.RefundReasonRequestedByCustomer)),
	}
	params.IdempotencyKey = stripelib.String(idempotencyKey)

	refund, err := c.c.V1Refunds.Create(ctx, params)

	var stripeErr *stripelib.Error
	if errors.As(err, &stripeErr) && stripeErr.Code == stripelib.ErrorCodeChargeAlreadyRefunded {
		return &pkgpayment.RefundPaymentResult{}, nil
	}

	if err != nil {
		return nil, fmt.Errorf("stripe: refund payment intent: %w", err)
	}

	return &pkgpayment.RefundPaymentResult{RefundID: refund.ID}, nil
}

func (c *Client) ParseWebhookEvent(payload []byte, signature string) (*pkgpayment.WebhookEvent, error) {
	event, err := webhook.ConstructEventWithOptions(payload, signature, c.cfg.WebhookSecret,
		webhook.ConstructEventOptions{IgnoreAPIVersionMismatch: true})
	if err != nil {
		return nil, fmt.Errorf("stripe: construct webhook event: %w", err)
	}

	result := &pkgpayment.WebhookEvent{
		ID:   event.ID,
		Type: string(event.Type),
	}

	if strings.HasPrefix(string(event.Type), "payment_intent.") {
		var id string
		id, err = getIntentID(event)
		if err != nil {
			return nil, fmt.Errorf("stripe: get intent id from webhook event: %w", err)
		}
		result.IntentID = id
	}

	return result, nil
}
