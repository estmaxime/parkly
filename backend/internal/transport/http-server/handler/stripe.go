package handler

import (
	"context"
	"github.com/stripe/stripe-go/v85"
	"github.com/stripe/stripe-go/v85/webhook"
	"go.uber.org/zap"
	"io"
	"net/http"
)

type StripeWebhook struct {
	secret string
	log    *zap.Logger
}

func NewStripeWebhook() *StripeWebhook {
	return &StripeWebhook{}
}

func (sw *StripeWebhook) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	const maxBody = 1 << 20
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		http.Error(w, "read body", http.StatusServiceUnavailable)
		return
	}

	event, err := webhook.ConstructEvent(body, r.Header.Get("Stripe-Signature"), sw.secret)
	if err != nil {
		sw.log.Warn("invalid stripe signature", zap.Error(err))
		http.Error(w, "invalid signature", http.StatusBadRequest)
		return
	}

	//fresh, err := sw.seen.MarkSeen(r.Context(), event.ID)
	//if err != nil {
	//	http.Error(w, "dedupe", http.StatusServiceUnavailable)
	//	return
	//}
	//if !fresh {
	//	w.WriteHeader(http.StatusOK)
	//	return
	//}

	if err = sw.handleEvent(r.Context(), event); err != nil {
		//sw.log.Error("webhook handler failed",
		//	"event_id", event.ID, "type", event.Type, "err", err)
		_ = err
		http.Error(w, "handler failed", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (sw *StripeWebhook) handleEvent(ctx context.Context, event stripe.Event) error {
	return nil
}
