package stripe

import (
	"encoding/json"
	"github.com/stripe/stripe-go/v85"
)

const (
	EventPaymentIntentCreated       = "payment_intent.created"
	EventPaymentIntentProcessing    = "payment_intent.processing"
	EventPaymentIntentSucceeded     = "payment_intent.succeeded"
	EventPaymentIntentPaymentFailed = "payment_intent.payment_failed"
	EventPaymentIntentCanceled      = "payment_intent.canceled"
)

func getIntentID(event stripe.Event) (string, error) {
	var obj map[string]interface{}

	if err := json.Unmarshal(event.Data.Raw, &obj); err != nil {
		return "", err
	}

	if id, ok := obj["id"].(string); ok {
		return id, nil
	}

	return "", nil
}
