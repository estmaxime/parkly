package config

// EmailConfig is the email block of the service config: the SMTP server that
// sends emails, and what every email says about Parkly.
type EmailConfig struct {
	Host string `yaml:"host" validate:"required,hostname|ip" env:"EMAIL_HOST"`
	// Port 465 is TLS from the first byte. Any other port has to offer STARTTLS.
	Port int `yaml:"port" validate:"required,min=1,max=65535" env:"EMAIL_PORT"`
	// DisableTLS sends in clear text. Only for a local server, such as Mailpit.
	DisableTLS bool `yaml:"disable_tls" env:"EMAIL_DISABLE_TLS"`
	// Username is empty for a server without authentication, such as Mailpit.
	Username string `yaml:"username" env:"EMAIL_USERNAME"`
	Password string `yaml:"password" env:"EMAIL_PASSWORD"`
	// Sender is the From header, such as "Parkly <bookings@example.com>".
	Sender string `yaml:"sender" validate:"required" env:"EMAIL_SENDER"`
	// SupportEmail gets the replies and is in every footer.
	SupportEmail string `yaml:"support_email" validate:"required,email" env:"EMAIL_SUPPORT_EMAIL"`
	// AppURL is the https address whose paths open the app's screens. Leave it
	// empty until such links work: emails then have no buttons.
	AppURL string `yaml:"app_url" validate:"omitempty,url" env:"EMAIL_APP_URL"`
}
