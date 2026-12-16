package handler

import (
	"context"
	"errors"
	"net/http"
	"testing"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	apperrs "github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/mocks/handler"
	"github.com/PureTeamLead/parkly/pkg/oauth"
	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"google.golang.org/api/idtoken"
)

func TestOAuthHandlerGoogleLoginValidation(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name       string
		body       string
		wantStatus int
		wantMsg    string
	}{
		{name: "missing id token", body: `{"device_id":"ios-1"}`, wantStatus: http.StatusBadRequest, wantMsg: "validation failed"},
		{name: "missing device id", body: `{"id_token":"token"}`, wantStatus: http.StatusBadRequest, wantMsg: "validation failed"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			userSvc := handlermocks.NewMockUserService(ctrl)
			_, c, rec := newJSONContext(t, http.MethodPost, "/oauth/google", testCase.body)
			h := NewOAuthHandler(userSvc, zap.NewNop(), &oauth.GoogleOAuthConfig{ClientID: "client"})
			if err := h.GoogleLogin(c); err != nil {
				t.Fatalf("GoogleLogin: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			got := decodeResponse(t, rec)
			if got.Message != testCase.wantMsg {
				t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
			}
		})
	}
}

func TestOAuthHandlerGoogleLoginTokenPayload(t *testing.T) {
	t.Parallel()
	userID := uuid.New()
	testCases := []struct {
		name       string
		payload    *idtoken.Payload
		validate   error
		setup      func(*handlermocks.MockUserService)
		wantStatus int
		wantMsg    string
	}{
		{
			name:       "invalid token",
			validate:   errors.New("invalid token"),
			wantStatus: http.StatusUnauthorized,
			wantMsg:    "invalid Google ID token",
		},
		{
			name: "missing claims",
			payload: &idtoken.Payload{
				Subject: "",
				Claims:  map[string]interface{}{"email": ""},
			},
			wantStatus: http.StatusUnauthorized,
			wantMsg:    "Google token payload is invalid",
		},
		{
			name: "email not verified",
			payload: &idtoken.Payload{
				Subject: "google-1",
				Claims: map[string]interface{}{
					"email":          "jane@example.com",
					"email_verified": false,
				},
			},
			wantStatus: http.StatusBadRequest,
			wantMsg:    "Google email not verified",
		},
		{
			name: "service error",
			payload: &idtoken.Payload{
				Subject: "google-1",
				Claims: map[string]interface{}{
					"email":          "jane@example.com",
					"email_verified": true,
					"given_name":     "Jane",
					"family_name":    "Driver",
				},
			},
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().
					LoginOrCreateOAuthUser(gomock.Any(), "google", "google-1", "jane@example.com", "Jane", "Driver", "ios-1").
					Return(nil, apperrs.ErrInvalidInput("oauth failed", nil))
			},
			wantStatus: http.StatusBadRequest,
			wantMsg:    "oauth failed",
		},
		{
			name: "success",
			payload: &idtoken.Payload{
				Subject: "google-1",
				Claims: map[string]interface{}{
					"email":          "jane@example.com",
					"email_verified": true,
					"given_name":     "Jane",
					"family_name":    "Driver",
				},
			},
			setup: func(svc *handlermocks.MockUserService) {
				svc.EXPECT().
					LoginOrCreateOAuthUser(gomock.Any(), "google", "google-1", "jane@example.com", "Jane", "Driver", "ios-1").
					Return(&appdto.AuthResult{
						TokenPair: appdto.TokenPair{AccessToken: "access", RefreshToken: "refresh"},
						UserID:    userID,
						Role:      string(entity.UserRoleRegular),
					}, nil)
			},
			wantStatus: http.StatusOK,
			wantMsg:    "logged in successfully via Google OAuth",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			userSvc := handlermocks.NewMockUserService(ctrl)
			if testCase.setup != nil {
				testCase.setup(userSvc)
			}
			_, c, rec := newJSONContext(t, http.MethodPost, "/oauth/google", `{"id_token":"token","device_id":"ios-1"}`)
			h := NewOAuthHandler(userSvc, zap.NewNop(), &oauth.GoogleOAuthConfig{ClientID: "client"})
			h.validateIDToken = func(context.Context, string, string) (*idtoken.Payload, error) {
				return testCase.payload, testCase.validate
			}
			if err := h.GoogleLogin(c); err != nil {
				t.Fatalf("GoogleLogin: %v", err)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			got := decodeResponse(t, rec)
			if got.Message != testCase.wantMsg {
				t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
			}
		})
	}
}
