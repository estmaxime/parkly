package stripe

import (
	"encoding/json"
	"fmt"

	stripelib "github.com/stripe/stripe-go/v85"
)

// intentID returns the id of the PaymentIntent a payment_intent.* event carries.
func intentID(event stripelib.Event) (string, error) {
	var object struct {
		ID string `json:"id"`
	}

	if err := json.Unmarshal(event.Data.Raw, &object); err != nil {
		return "", fmt.Errorf("decode event object: %w", err)
	}

	return object.ID, nil
}
