package stripe

import (
	"context"
	"encoding/json"
	"fmt"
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
	log    *slog.Logger
}

func NewWebhookHandler(secret string, orders OrderStore, seen EventDedupe, log *slog.Logger) *WebhookHandler {
	return &WebhookHandler{secret: secret, orders: orders, seen: seen, log: log}
}

func (h *WebhookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	const maxBody = 1 << 20
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		http.Error(w, "read body", http.StatusServiceUnavailable)
		return
	}

	event, err := webhook.ConstructEvent(body, r.Header.Get("Stripe-Signature"), h.secret)
	if err != nil {
		h.log.Warn("invalid stripe signature", "err", err)
		http.Error(w, "invalid signature", http.StatusBadRequest)
		return
	}

	fresh, err := h.seen.MarkSeen(r.Context(), event.ID)
	if err != nil {
		http.Error(w, "dedupe", http.StatusServiceUnavailable)
		return
	}
	if !fresh {
		w.WriteHeader(http.StatusOK)
		return
	}

	if err := h.handle(r.Context(), event); err != nil {
		h.log.Error("webhook handler failed",
			"event_id", event.ID, "type", event.Type, "err", err)
		http.Error(w, "handler failed", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *WebhookHandler) handle(ctx context.Context, event stripe.Event) error {
	switch event.Type {
	case "checkout.session.completed", "checkout.session.async_payment_succeeded":
		var sess stripe.CheckoutSession
		if err := json.Unmarshal(event.Data.Raw, &sess); err != nil {
			return fmt.Errorf("unmarshal session: %w", err)
		}
		if sess.PaymentStatus != stripe.CheckoutSessionPaymentStatusPaid {
			return nil // will succeed later via async_payment_succeeded
		}
		orderID := sess.Metadata["order_id"]
		if orderID == "" {
			return fmt.Errorf("missing order_id in session %s", sess.ID)
		}
		var piID string
		if sess.PaymentIntent != nil {
			piID = sess.PaymentIntent.ID
		}
		return h.orders.MarkPaid(ctx, orderID, piID)

	case "checkout.session.async_payment_failed", "payment_intent.payment_failed":
		var pi stripe.PaymentIntent
		if err := json.Unmarshal(event.Data.Raw, &pi); err != nil {
			return fmt.Errorf("unmarshal payment intent: %w", err)
		}
		orderID := pi.Metadata["order_id"]
		reason := "unknown"
		if pi.LastPaymentError != nil {
			reason = pi.LastPaymentError.Msg
		}
		return h.orders.MarkFailed(ctx, orderID, reason)

	default:
		h.log.Debug("unhandled stripe event", "type", event.Type)
	}
	return nil
}
