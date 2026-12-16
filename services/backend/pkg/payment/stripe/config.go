package stripe

type Config struct {
	SecretKey     string `yaml:"secret_key" json:"secret_key" env:"STRIPE_SECRET_KEY" validate:"required"`
	WebhookSecret string `yaml:"stripe_webhook_secret" json:"stripe_webhook_secret" env:"STRIPE_WEBHOOK_SECRET" validate:"required"`
}
