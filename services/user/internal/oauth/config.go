// Package oauth verifies sign-ins through third-party providers (Google).
package oauth

// GoogleOAuthConfig is the app's Google sign-in client.
type GoogleOAuthConfig struct {
	// ClientID is the OAuth client ID Google issues ID tokens to (their audience).
	ClientID string `yaml:"client_id" validate:"required" env:"GOOGLE_CLIENT_ID"`
}
