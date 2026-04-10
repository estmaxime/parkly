package stripe

import (
	"context"
	"fmt"
	"github.com/stripe/stripe-go/v85"
	"github.com/stripe/stripe-go/v85/ephemeralkey"
)

// TODO: add data to the create customer

type Client struct {
	c   *stripe.Client
	cfg *Config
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

func (c *Client) GetCustomer(ctx context.Context, customerID string) (*stripe.Customer, error) {
	//c.c.V1Customers.Search(ctx, &stripe.CustomerSearchParams{})
	// TODO
	return nil, nil
}

func (c *Client) CreatePaymentIntent(ctx context.Context, customer *stripe.Customer, amountCents int64, currency string) (*Payment, error) {
	const op = "stripe.(Client).CreatePaymentIntent"

	intent, err := c.c.V1PaymentIntents.Create(ctx, &stripe.PaymentIntentCreateParams{
		Amount:   stripe.Int64(amountCents),
		Currency: stripe.String(currency),
		Customer: stripe.String(customer.ID),
		AutomaticPaymentMethods: &stripe.PaymentIntentCreateAutomaticPaymentMethodsParams{
			Enabled: stripe.Bool(true),
		},
	})

	ephKey, err := ephemeralkey.New(&stripe.EphemeralKeyParams{
		Customer:      stripe.String(customer.ID),
		StripeVersion: stripe.String(c.cfg.Version),
	})
	if err != nil {
		return nil, ErrFailedCreateEphemeralKey
	}

	return NewPayment(intent, ephKey, customer.ID)
}

func (c *Client) HandleEvent(ctx context.Context, event stripe.Event) error {
	//switch event.Type {
	//case "checkout.session.completed", "checkout.session.async_payment_succeeded":
	//	var sess stripe.CheckoutSession
	//	if err := json.Unmarshal(event.Data.Raw, &sess); err != nil {
	//		return fmt.Errorf("unmarshal session: %w", err)
	//	}
	//	if sess.PaymentStatus != stripe.CheckoutSessionPaymentStatusPaid {
	//		return nil // will succeed later via async_payment_succeeded
	//	}
	//	orderID := sess.Metadata["order_id"]
	//	if orderID == "" {
	//		return fmt.Errorf("missing order_id in session %s", sess.ID)
	//	}
	//	var piID string
	//	if sess.PaymentIntent != nil {
	//		piID = sess.PaymentIntent.ID
	//	}
	//	return h.orders.MarkPaid(ctx, orderID, piID)
	//
	//case "checkout.session.async_payment_failed", "payment_intent.payment_failed":
	//	var pi stripe.PaymentIntent
	//	if err := json.Unmarshal(event.Data.Raw, &pi); err != nil {
	//		return fmt.Errorf("unmarshal payment intent: %w", err)
	//	}
	//	orderID := pi.Metadata["order_id"]
	//	reason := "unknown"
	//	if pi.LastPaymentError != nil {
	//		reason = pi.LastPaymentError.Msg
	//	}
	//	return h.orders.MarkFailed(ctx, orderID, reason)
	//
	//default:
	//	h.log.Debug("unhandled stripe event", "type", event.Type)
	//}
	return nil
}
