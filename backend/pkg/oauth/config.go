package oauth

type GoogleOAuthConfig struct {
	ClientID string `yaml:"client_id" env:"GOOGLE_CLIENT_ID" validate:"required"`
}
