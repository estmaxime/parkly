package oauth

import (
	"context"
	"fmt"

	"google.golang.org/api/idtoken"

	"github.com/estmaxime/parkly/services/user/internal/service"
	"github.com/estmaxime/parkly/services/user/internal/service/dto"
)

// GoogleVerifier checks ID tokens from the app's Google sign-in against
// Google's keys and the app's client ID.
type GoogleVerifier struct {
	clientID string
}

var _ service.GoogleTokenVerifier = (*GoogleVerifier)(nil)

// NewGoogleVerifier returns a GoogleVerifier for cfg.
func NewGoogleVerifier(cfg GoogleOAuthConfig) *GoogleVerifier {
	return &GoogleVerifier{clientID: cfg.ClientID}
}

// Verify returns the account the ID token describes, or an error when Google
// didn't sign it for this app or it expired.
func (v *GoogleVerifier) Verify(ctx context.Context, idToken string) (*dto.GoogleIdentity, error) {
	payload, err := idtoken.Validate(ctx, idToken, v.clientID)
	if err != nil {
		return nil, fmt.Errorf("oauth: validate google id token: %w", err)
	}

	return &dto.GoogleIdentity{
		Subject:       payload.Subject,
		Email:         stringClaim(payload.Claims, "email"),
		EmailVerified: boolClaim(payload.Claims, "email_verified"),
		GivenName:     stringClaim(payload.Claims, "given_name"),
		FamilyName:    stringClaim(payload.Claims, "family_name"),
	}, nil
}

// stringClaim returns the claim name, or "" when it is missing or not a string.
func stringClaim(claims map[string]any, name string) string {
	value, ok := claims[name].(string)
	if !ok {
		return ""
	}

	return value
}

// boolClaim returns the claim name, or false when it is missing or not a boolean.
func boolClaim(claims map[string]any, name string) bool {
	value, ok := claims[name].(bool)

	return ok && value
}
