package stripe

import "errors"

var (
	ErrFailedCreateEphemeralKey    = errors.New("failed to create ephemeral key")
	ErrFailedToCreatePaymentIntent = errors.New("failed to create payment intent")
)
