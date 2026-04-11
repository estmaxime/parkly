package stripe

import (
	"context"

	"go.uber.org/zap"
)

type EventDedupe interface {
	MarkSeen(ctx context.Context, eventID string) (fresh bool, err error)
}

// OrderStore is the domain interface for updating payment/booking state from webhook events.
type OrderStore interface {
	SyncPaymentStatus(ctx context.Context, paymentIntentID, status string) error
}

type WebhookHandler struct {
	secret string
	orders OrderStore
	seen   EventDedupe
	l      *zap.Logger
}

func NewWebhookHandler(secret string, orders OrderStore, seen EventDedupe, log *zap.Logger) *WebhookHandler {
	return &WebhookHandler{secret: secret, orders: orders, seen: seen, l: log}
}
