package stripe

import (
	"context"
	"encoding/json"
	"fmt"
	"go.uber.org/zap"
	"io"
	"log/slog"
	"net/http"

	"github.com/stripe/stripe-go/v85"
	"github.com/stripe/stripe-go/v85/webhook"
)

type EventDedupe interface {
	MarkSeen(ctx context.Context, eventID string) (fresh bool, err error)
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
