package stripe

// Config holds the Stripe secrets. Both come from the environment and are never committed.
type Config struct {
	// SecretKey is the API key (sk_test_... outside production).
	SecretKey string `yaml:"secret_key" validate:"required" env:"STRIPE_SECRET_KEY"`
	// WebhookSecret checks the Stripe-Signature of webhook events (whsec_...).
	WebhookSecret string `yaml:"webhook_secret" validate:"required" env:"STRIPE_WEBHOOK_SECRET"`
}
