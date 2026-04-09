package stripe

import (
	"context"
	"fmt"
	"github.com/stripe/stripe-go/v85"
)

// TODO: add data to the create customer

type Client struct {
	c   *stripe.Client
	cfg *Config
}

type CheckoutInput struct {
	CustomerID string
	OrderID    string
	PriceID    string
	Quantity   int64
	SuccessURL string
	CancelURL  string
}

func NewClient(ctx context.Context, config *Config) *Client {
	sc := stripe.NewClient(config.SecretKey)
	return &Client{c: sc, cfg: config}
}

func (c *Client) CreateCustomer(ctx context.Context, email, userID string) (*stripe.Customer, error) {
	params := &stripe.CustomerCreateParams{
		Email: stripe.String(email),
		Metadata: map[string]string{
			"user_id": userID,
		},
	}
	params.IdempotencyKey = stripe.String("customer-create-" + userID)

	cust, err := c.c.V1Customers.Create(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("stripe create customer: %w", err)
	}
	return cust, nil
}

func (c *Client) CreateCheckoutSession(ctx context.Context, in CheckoutInput) (*stripe.CheckoutSession, error) {
	params := &stripe.CheckoutSessionCreateParams{
		Mode:       stripe.String(string(stripe.CheckoutSessionModePayment)),
		Customer:   stripe.String(in.CustomerID),
		SuccessURL: stripe.String(in.SuccessURL + "?session_id={CHECKOUT_SESSION_ID}"),
		CancelURL:  stripe.String(in.CancelURL),
		LineItems: []*stripe.CheckoutSessionCreateLineItemParams{
			{
				Price:    stripe.String(in.PriceID),
				Quantity: stripe.Int64(in.Quantity),
			},
		},
		Metadata: map[string]string{
			"order_id": in.OrderID,
		},
		PaymentIntentData: &stripe.CheckoutSessionCreatePaymentIntentDataParams{
			Metadata: map[string]string{
				"order_id": in.OrderID,
			},
		},
	}
	// Same order_id => same session on retry.
	params.IdempotencyKey = stripe.String("checkout-" + in.OrderID)

	sess, err := c.c.V1CheckoutSessions.Create(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("stripe create checkout session: %w", err)
	}
	return sess, nil
}

// RetrieveCheckoutSession — useful in your /success handler to confirm payment
// without waiting on the webhook. Always reconcile with webhooks as source of truth.
func (c *Client) RetrieveCheckoutSession(ctx context.Context, sessionID string) (*stripe.CheckoutSession, error) {
	params := &stripe.CheckoutSessionRetrieveParams{}
	params.AddExpand("line_items")
	params.AddExpand("payment_intent")

	sess, err := c.c.V1CheckoutSessions.Retrieve(ctx, sessionID, params)
	if err != nil {
		return nil, fmt.Errorf("stripe retrieve session: %w", err)
	}
	return sess, nil
}
