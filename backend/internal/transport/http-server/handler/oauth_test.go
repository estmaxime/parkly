package handler_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/config"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler/mocks"
	"github.com/google/uuid"
	"google.golang.org/api/idtoken"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func oauthAuthResult(userID uuid.UUID, role string) *appdto.AuthResult {
	return &appdto.AuthResult{
		TokenPair: appdto.TokenPair{
			AccessToken:  "access-token",
			RefreshToken: "refresh-token",
		},
		UserID: userID,
		Role:   role,
	}
}

func oauthConfig() *config.GoogleOAuthConfig {
	return &config.GoogleOAuthConfig{ClientID: "google-client-id"}
}

func TestOAuthHandler_GoogleLogin(t *testing.T) {
	t.Parallel()

	t.Run("validation failure returns 400", func(t *testing.T) {
		t.Parallel()

		e := newValidatingEcho(t)
		h := handler.NewOAuthHandlerWithValidator(&mocks.FakeUserService{}, zap.NewNop(), oauthConfig(), &mocks.FakeGoogleIDTokenValidator{})
		c, rec := jsonCtx(e, http.MethodPost, "/oauth/google", `{}`)

		require.NoError(t, h.GoogleLogin(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("manual required-field check returns 400", func(t *testing.T) {
		t.Parallel()

		e := newTestEcho(t)
		h := handler.NewOAuthHandlerWithValidator(&mocks.FakeUserService{}, zap.NewNop(), oauthConfig(), &mocks.FakeGoogleIDTokenValidator{})
		c, rec := jsonCtx(e, http.MethodPost, "/oauth/google", `{"id_token":"","device_id":""}`)

		require.NoError(t, h.GoogleLogin(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("invalid google token returns 401", func(t *testing.T) {
		t.Parallel()

		e := newTestEcho(t)
		validator := &mocks.FakeGoogleIDTokenValidator{
			ValidateFn: func(_ context.Context, idToken, audience string) (*idtoken.Payload, error) {
				assert.Equal(t, "bad-token", idToken)
				assert.Equal(t, "google-client-id", audience)
				return nil, errors.New("invalid token")
			},
		}

		h := handler.NewOAuthHandlerWithValidator(&mocks.FakeUserService{}, zap.NewNop(), oauthConfig(), validator)
		c, rec := jsonCtx(e, http.MethodPost, "/oauth/google", `{"id_token":"bad-token","device_id":"device-1"}`)

		require.NoError(t, h.GoogleLogin(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("missing required claims returns 401", func(t *testing.T) {
		t.Parallel()

		e := newTestEcho(t)
		validator := &mocks.FakeGoogleIDTokenValidator{
			ValidateFn: func(_ context.Context, _, _ string) (*idtoken.Payload, error) {
				return &idtoken.Payload{
					Subject: "",
					Claims: map[string]interface{}{
						"email":          "",
						"email_verified": true,
					},
				}, nil
			},
		}

		h := handler.NewOAuthHandlerWithValidator(&mocks.FakeUserService{}, zap.NewNop(), oauthConfig(), validator)
		c, rec := jsonCtx(e, http.MethodPost, "/oauth/google", `{"id_token":"token","device_id":"device-2"}`)

		require.NoError(t, h.GoogleLogin(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("unverified google email returns 400", func(t *testing.T) {
		t.Parallel()

		e := newTestEcho(t)
		validator := &mocks.FakeGoogleIDTokenValidator{
			ValidateFn: func(_ context.Context, _, _ string) (*idtoken.Payload, error) {
				return &idtoken.Payload{
					Subject: "google-user-1",
					Claims: map[string]interface{}{
						"email":          "john@example.com",
						"email_verified": false,
					},
				}, nil
			},
		}

		h := handler.NewOAuthHandlerWithValidator(&mocks.FakeUserService{}, zap.NewNop(), oauthConfig(), validator)
		c, rec := jsonCtx(e, http.MethodPost, "/oauth/google", `{"id_token":"token","device_id":"device-3"}`)

		require.NoError(t, h.GoogleLogin(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("service error is mapped", func(t *testing.T) {
		t.Parallel()

		e := newTestEcho(t)
		validator := &mocks.FakeGoogleIDTokenValidator{
			ValidateFn: func(_ context.Context, _, _ string) (*idtoken.Payload, error) {
				return &idtoken.Payload{
					Subject: "google-user-2",
					Claims: map[string]interface{}{
						"email":          "john@example.com",
						"email_verified": true,
						"given_name":     "John",
						"family_name":    "Doe",
					},
				}, nil
			},
		}
		svc := &mocks.FakeUserService{
			LoginOrCreateOAuthUserFn: func(_ context.Context, _, _, _, _, _, _ string) (*appdto.AuthResult, error) {
				return nil, apperrs.ErrInternal("oauth failed", nil)
			},
		}

		h := handler.NewOAuthHandlerWithValidator(svc, zap.NewNop(), oauthConfig(), validator)
		c, rec := jsonCtx(e, http.MethodPost, "/oauth/google", `{"id_token":"token","device_id":"device-4"}`)

		require.NoError(t, h.GoogleLogin(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()

		e := newTestEcho(t)
		userID := uuid.New()
		validator := &mocks.FakeGoogleIDTokenValidator{
			ValidateFn: func(_ context.Context, idToken, audience string) (*idtoken.Payload, error) {
				assert.Equal(t, "good-token", idToken)
				assert.Equal(t, "google-client-id", audience)
				return &idtoken.Payload{
					Subject: "google-user-3",
					Claims: map[string]interface{}{
						"email":          "john@example.com",
						"email_verified": true,
						"given_name":     "John",
						"family_name":    "Doe",
					},
				}, nil
			},
		}
		svc := &mocks.FakeUserService{
			LoginOrCreateOAuthUserFn: func(_ context.Context, provider, providerUserID, email, firstname, lastname, deviceID string) (*appdto.AuthResult, error) {
				assert.Equal(t, "google", provider)
				assert.Equal(t, "google-user-3", providerUserID)
				assert.Equal(t, "john@example.com", email)
				assert.Equal(t, "John", firstname)
				assert.Equal(t, "Doe", lastname)
				assert.Equal(t, "device-5", deviceID)
				return oauthAuthResult(userID, "normal_user"), nil
			},
		}

		h := handler.NewOAuthHandlerWithValidator(svc, zap.NewNop(), oauthConfig(), validator)
		c, rec := jsonCtx(e, http.MethodPost, "/oauth/google", `{"id_token":"good-token","device_id":"device-5"}`)

		require.NoError(t, h.GoogleLogin(c))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), userID.String())
	})
}
