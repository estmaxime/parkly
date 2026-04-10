package stripe

import (
	"github.com/stripe/stripe-go/v85"
	"time"
)

type Event struct {
	ID          string
	Type        string
	ProcessedAt time.Time
}

type Payment struct {
	Intent       *stripe.PaymentIntent
	EphemeralKey *stripe.EphemeralKey
	CustomerID   string
}

func NewPayment(intent *stripe.PaymentIntent, ephKey *stripe.EphemeralKey, customerID string) (*Payment, error) {
	return &Payment{
		Intent:       intent,
		EphemeralKey: ephKey,
		CustomerID:   customerID,
	}, nil
}

func NewEvent(id, eventType string) *Event {
	return &Event{
		ID:          id,
		Type:        eventType,
		ProcessedAt: time.Now(),
	}
}
