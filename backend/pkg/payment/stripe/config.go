package stripe

type Config struct {
	SecretKey           string `yaml:"secret_key" json:"secret_key" env:"STRIPE_SECRET_KEY" validate:"required"`
	StripeWebhookSecret string `yaml:"stripe_webhook_secret" json:"stripe_webhook_secret" env:"STRIPE_WEBHOOK_SECRET" validate:"required"`
	SuccessURL          string `yaml:"success_url" json:"success_url" env:"STRIPE_SUCCESS_URL" validate:"required,url"`
	CancelURL           string `yaml:"cancel_url" json:"cancel_url" env:"STRIPE_CANCEL_URL" validate:"required,url"`
	Port                string `yaml:"port" json:"port" env:"STRIPE_PORT" validate:"required"`
}
