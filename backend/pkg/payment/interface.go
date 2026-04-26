package payment

import "context"

type CreatePaymentResult struct {
	IntentID     string
	ClientSecret string
	EphemeralKey string
	CustomerID   string
}

type WebhookEvent struct {
	ID       string
	Type     string
	IntentID string
}

type Service interface {
	CreateCustomer(ctx context.Context, email, userID string) (string, error)
	CreatePaymentIntent(ctx context.Context, customerID string, amountCents int64, currency string) (*CreatePaymentResult, error)
	ParseWebhookEvent(payload []byte, signature string) (*WebhookEvent, error)
	TestConnection(ctx context.Context) error
}
