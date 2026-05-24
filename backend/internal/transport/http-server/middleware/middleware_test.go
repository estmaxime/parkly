package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/infrastructure/token"
	"github.com/PureTeamLead/parkly/internal/transport/http-server/dto/response"
	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

func TestRequestID(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name string
	}{
		{name: "sets request id"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			e := echo.New()
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			called := false
			handler := RequestID()(func(c echo.Context) error {
				called = true
				if _, ok := c.Get(RequestIDKey).(string); !ok {
					t.Fatal("expected request id in echo context")
				}
				return c.NoContent(http.StatusAccepted)
			})

			if err := handler(c); err != nil {
				t.Fatalf("RequestID middleware: %v", err)
			}
			if !called {
				t.Fatal("expected next handler to be called")
			}
			if rec.Code != http.StatusAccepted {
				t.Fatalf("expected status %d, got %d", http.StatusAccepted, rec.Code)
			}
		})
	}
}

func TestIncludeLogger(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name string
	}{
		{name: "stores logger"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			e := echo.New()
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)
			logger := zap.NewNop()

			handler := IncludeLogger(logger)(func(c echo.Context) error {
				if got, ok := c.Get(LoggerKey).(*zap.Logger); !ok || got != logger {
					t.Fatalf("expected logger in echo context, got %v ok=%v", got, ok)
				}
				return c.NoContent(http.StatusAccepted)
			})

			if err := handler(c); err != nil {
				t.Fatalf("IncludeLogger middleware: %v", err)
			}
			if rec.Code != http.StatusAccepted {
				t.Fatalf("expected status %d, got %d", http.StatusAccepted, rec.Code)
			}
		})
	}
}

func TestRequireRole(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name       string
		ctx        context.Context
		wantStatus int
		wantMsg    string
		nextCalled bool
	}{
		{
			name:       "role allowed",
			ctx:        utils.WithUserRole(context.Background(), string(entity.AdminRole)),
			wantStatus: http.StatusAccepted,
			nextCalled: true,
		},
		{
			name:       "role missing",
			ctx:        context.Background(),
			wantStatus: http.StatusForbidden,
			wantMsg:    "user role has insufficient permissions to access this resource",
		},
		{
			name:       "role mismatch",
			ctx:        utils.WithUserRole(context.Background(), string(entity.UserRoleRegular)),
			wantStatus: http.StatusForbidden,
			wantMsg:    "user role has insufficient permissions to access this resource",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			e := echo.New()
			req := httptest.NewRequest(http.MethodGet, "/admin", nil).WithContext(testCase.ctx)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			called := false
			handler := RequireRole(string(entity.AdminRole))(func(c echo.Context) error {
				called = true
				return c.NoContent(http.StatusAccepted)
			})

			if err := handler(c); err != nil {
				t.Fatalf("RequireRole middleware: %v", err)
			}
			if called != testCase.nextCalled {
				t.Fatalf("expected nextCalled=%v, got %v", testCase.nextCalled, called)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			if testCase.wantMsg != "" {
				var got response.Response
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if got.Message != testCase.wantMsg {
					t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
				}
			}
		})
	}
}

func TestJWTAuth(t *testing.T) {
	t.Parallel()
	signingKey := []byte("test-secret")
	userID := uuid.New()
	validToken, err := token.GenerateAccessToken(userID, string(entity.OwnerRole), signingKey, time.Hour)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	expiredToken, err := token.GenerateAccessToken(userID, string(entity.OwnerRole), signingKey, -time.Hour)
	if err != nil {
		t.Fatalf("generate expired token: %v", err)
	}

	testCases := []struct {
		name       string
		authHeader string
		wantStatus int
		wantMsg    string
		nextCalled bool
	}{
		{
			name:       "missing authorization header",
			wantStatus: http.StatusUnauthorized,
			wantMsg:    "missing authorization header",
		},
		{
			name:       "invalid scheme",
			authHeader: "Basic " + validToken,
			wantStatus: http.StatusUnauthorized,
			wantMsg:    "invalid authorization scheme",
		},
		{
			name:       "empty bearer token",
			authHeader: "Bearer ",
			wantStatus: http.StatusUnauthorized,
			wantMsg:    "missing access token",
		},
		{
			name:       "expired token",
			authHeader: "Bearer " + expiredToken,
			wantStatus: http.StatusUnauthorized,
			wantMsg:    "invalid or expired token",
		},
		{
			name:       "valid token",
			authHeader: "Bearer " + validToken,
			wantStatus: http.StatusAccepted,
			nextCalled: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			e := echo.New()
			req := httptest.NewRequest(http.MethodGet, "/private", nil)
			if testCase.authHeader != "" {
				req.Header.Set(echo.HeaderAuthorization, testCase.authHeader)
			}
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			called := false
			handler := JWTAuth(signingKey, zap.NewNop())(func(c echo.Context) error {
				called = true
				gotUserID, ok := utils.GetUserID(c.Request().Context())
				if !ok || gotUserID != userID {
					t.Fatalf("expected user id %s, got %s ok=%v", userID, gotUserID, ok)
				}
				gotRole, ok := utils.GetUserRole(c.Request().Context())
				if !ok || gotRole != string(entity.OwnerRole) {
					t.Fatalf("expected role %q, got %q ok=%v", string(entity.OwnerRole), gotRole, ok)
				}
				return c.NoContent(http.StatusAccepted)
			})

			if err := handler(c); err != nil {
				t.Fatalf("JWTAuth middleware: %v", err)
			}
			if called != testCase.nextCalled {
				t.Fatalf("expected nextCalled=%v, got %v", testCase.nextCalled, called)
			}
			if rec.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", testCase.wantStatus, rec.Code, rec.Body.String())
			}
			if testCase.wantMsg != "" {
				var got response.Response
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if got.Message != testCase.wantMsg {
					t.Fatalf("expected message %q, got %q", testCase.wantMsg, got.Message)
				}
			}
		})
	}
}
