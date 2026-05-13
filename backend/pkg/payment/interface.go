package payment

import "context"

const PaymentIntentStatusSucceeded = "succeeded"

type CreatePaymentResult struct {
	IntentID     string
	ClientSecret string
	EphemeralKey string
	CustomerID   string
}

type CreatePaymentIntentOptions struct {
	IdempotencyKey string
	Metadata       map[string]string
}

type RefundPaymentResult struct {
	RefundID string
}

type PaymentIntentDetails struct {
	IntentID            string
	Metadata            map[string]string
	Status              string
	AmountCents         int64
	AmountReceivedCents int64
}

type WebhookEvent struct {
	ID       string
	Type     string
	IntentID string
}

type Service interface {
	CreateCustomer(ctx context.Context, email, userID string) (string, error)
	CreatePaymentIntent(ctx context.Context, customerID string, amountCents int64, currency string, options *CreatePaymentIntentOptions) (*CreatePaymentResult, error)
	GetPaymentIntent(ctx context.Context, paymentIntentID string) (*PaymentIntentDetails, error)
	RefundPaymentIntent(ctx context.Context, paymentIntentID string, amountCents int64, idempotencyKey string) (*RefundPaymentResult, error)
	ParseWebhookEvent(payload []byte, signature string) (*WebhookEvent, error)
	TestConnection(ctx context.Context) error
}
