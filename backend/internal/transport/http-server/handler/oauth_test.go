package handler_test

import (
	"errors"
	"net/http"
	"testing"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/handler/mocks"
	"github.com/PureTeamLead/parkly/pkg/oauth"
	"github.com/google/uuid"
	"google.golang.org/api/idtoken"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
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

func oauthConfig() *oauth.GoogleOAuthConfig {
	return &oauth.GoogleOAuthConfig{ClientID: "google-client-id"}
}

func newOAuthMocks(t *testing.T) (*mocks.MockUserService, *mocks.MockGoogleIDTokenValidator) {
	t.Helper()
	ctrl := gomock.NewController(t)
	return mocks.NewMockUserService(ctrl), mocks.NewMockGoogleIDTokenValidator(ctrl)
}

func TestOAuthHandler_GoogleLogin(t *testing.T) {
	t.Parallel()

	t.Run("validation failure returns 400 without calling validator", func(t *testing.T) {
		t.Parallel()
		e := newValidatingEcho(t)
		svc, validator := newOAuthMocks(t)

		h := handler.NewOAuthHandlerWithValidator(svc, zap.NewNop(), oauthConfig(), validator)
		c, rec := jsonCtx(e, http.MethodPost, "/oauth/google", `{}`)

		require.NoError(t, h.GoogleLogin(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("manual required-field check returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc, validator := newOAuthMocks(t)

		h := handler.NewOAuthHandlerWithValidator(svc, zap.NewNop(), oauthConfig(), validator)
		c, rec := jsonCtx(e, http.MethodPost, "/oauth/google", `{"id_token":"","device_id":""}`)

		require.NoError(t, h.GoogleLogin(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("invalid google token returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc, validator := newOAuthMocks(t)

		validator.EXPECT().
			Validate(gomock.Any(), "bad-token", "google-client-id").
			Return(nil, errors.New("invalid token"))

		h := handler.NewOAuthHandlerWithValidator(svc, zap.NewNop(), oauthConfig(), validator)
		c, rec := jsonCtx(e, http.MethodPost, "/oauth/google", `{"id_token":"bad-token","device_id":"device-1"}`)

		require.NoError(t, h.GoogleLogin(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("missing required claims returns 401", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc, validator := newOAuthMocks(t)

		validator.EXPECT().
			Validate(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&idtoken.Payload{
				Subject: "",
				Claims: map[string]interface{}{
					"email":          "",
					"email_verified": true,
				},
			}, nil)

		h := handler.NewOAuthHandlerWithValidator(svc, zap.NewNop(), oauthConfig(), validator)
		c, rec := jsonCtx(e, http.MethodPost, "/oauth/google", `{"id_token":"token","device_id":"device-2"}`)

		require.NoError(t, h.GoogleLogin(c))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("unverified google email returns 400", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc, validator := newOAuthMocks(t)

		validator.EXPECT().
			Validate(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&idtoken.Payload{
				Subject: "google-user-1",
				Claims: map[string]interface{}{
					"email":          "john@example.com",
					"email_verified": false,
				},
			}, nil)

		h := handler.NewOAuthHandlerWithValidator(svc, zap.NewNop(), oauthConfig(), validator)
		c, rec := jsonCtx(e, http.MethodPost, "/oauth/google", `{"id_token":"token","device_id":"device-3"}`)

		require.NoError(t, h.GoogleLogin(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("service error is mapped to 500", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		svc, validator := newOAuthMocks(t)

		validator.EXPECT().
			Validate(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(&idtoken.Payload{
				Subject: "google-user-2",
				Claims: map[string]interface{}{
					"email":          "john@example.com",
					"email_verified": true,
					"given_name":     "John",
					"family_name":    "Doe",
				},
			}, nil)
		svc.EXPECT().
			LoginOrCreateOAuthUser(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, apperrs.ErrInternal("oauth failed", nil))

		h := handler.NewOAuthHandlerWithValidator(svc, zap.NewNop(), oauthConfig(), validator)
		c, rec := jsonCtx(e, http.MethodPost, "/oauth/google", `{"id_token":"token","device_id":"device-4"}`)

		require.NoError(t, h.GoogleLogin(c))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("success returns 200", func(t *testing.T) {
		t.Parallel()
		e := newTestEcho(t)
		userID := uuid.New()
		svc, validator := newOAuthMocks(t)

		validator.EXPECT().
			Validate(gomock.Any(), "good-token", "google-client-id").
			Return(&idtoken.Payload{
				Subject: "google-user-3",
				Claims: map[string]interface{}{
					"email":          "john@example.com",
					"email_verified": true,
					"given_name":     "John",
					"family_name":    "Doe",
				},
			}, nil)
		svc.EXPECT().
			LoginOrCreateOAuthUser(
				gomock.Any(),
				"google", "google-user-3", "john@example.com",
				"John", "Doe", "device-5",
			).
			Return(oauthAuthResult(userID, "normal_user"), nil)

		h := handler.NewOAuthHandlerWithValidator(svc, zap.NewNop(), oauthConfig(), validator)
		c, rec := jsonCtx(e, http.MethodPost, "/oauth/google", `{"id_token":"good-token","device_id":"device-5"}`)

		require.NoError(t, h.GoogleLogin(c))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), userID.String())
	})
}

func TestNewOAuthHandler(t *testing.T) {
	t.Parallel()

	t.Run("creates handler successfully", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockUserService(ctrl)
		h := handler.NewOAuthHandler(svc, zap.NewNop(), oauthConfig())
		assert.NotNil(t, h)
	})
}


// ---------------------------------------------------------------------------
// OAUTH – empty id_token / device_id manual check (oauth.go:77-79)
// noopValidator lets Validate pass; empty field hits the manual guard.
// ---------------------------------------------------------------------------

func TestOAuthHandler_GoogleLogin_EmptyIDToken(t *testing.T) {
	t.Parallel()
	e := echoWithNoopValidator()
	svc, validator := newOAuthMocks(t)
	h := handler.NewOAuthHandlerWithValidator(svc, zap.NewNop(), oauthConfig(), validator)
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/oauth/google", `{"id_token":"","device_id":"device-1"}`)
	require.NoError(t, h.GoogleLogin(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

// ---------------------------------------------------------------------------
// OAUTH – bind error path
// ---------------------------------------------------------------------------

func TestOAuthHandler_GoogleLogin_BindError(t *testing.T) {
	t.Parallel()
	e := echoWithFailingBinder()
	svc, validator := newOAuthMocks(t)
	h := handler.NewOAuthHandlerWithValidator(svc, zap.NewNop(), oauthConfig(), validator)
	c, rec := jsonCtxWithEcho(e, http.MethodPost, "/oauth/google", `{broken`)
	require.NoError(t, h.GoogleLogin(c))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}