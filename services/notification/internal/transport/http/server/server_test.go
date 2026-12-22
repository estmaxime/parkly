package server_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/httpserver"
	"github.com/estmaxime/parkly/services/shared/httpserver/httpservertest"

	"github.com/estmaxime/parkly/services/notification/internal/service/errs"
	"github.com/estmaxime/parkly/services/notification/internal/transport/http/handler"
	"github.com/estmaxime/parkly/services/notification/internal/transport/http/oapi"
	"github.com/estmaxime/parkly/services/notification/internal/transport/http/server"
	handlermocks "github.com/estmaxime/parkly/services/notification/mocks/handler"
)

const (
	devicePath = "/v1/notifications/devices/parkly-3f1c2a9e"
	deviceID   = "parkly-3f1c2a9e"
	expoToken  = "ExponentPushToken[abc123]"
)

type fixture struct {
	e       *echo.Echo
	devices *handlermocks.MockDeviceService
	userID  uuid.UUID
	token   string
}

func newFixture(t *testing.T) fixture {
	t.Helper()

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	signer, err := auth.NewSigner("k1", priv, "parkly", time.Hour)
	if err != nil {
		t.Fatalf("NewSigner: %v", err)
	}

	verifier, err := auth.NewVerifier("parkly", map[string]ed25519.PublicKey{"k1": pub})
	if err != nil {
		t.Fatalf("NewVerifier: %v", err)
	}

	userID := uuid.New()

	token, err := signer.Sign(userID, auth.RoleUser)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	devices := handlermocks.NewMockDeviceService(gomock.NewController(t))

	cfg := httpserver.Config{
		Host: "127.0.0.1", Port: "0", RWTimeout: time.Second, IdleTimeout: time.Second, BodyLimit: "64K",
		CORS: httpserver.CORSConfig{
			AllowedOrigins: []string{"*"}, AllowedMethods: []string{"PUT", "DELETE"}, AllowedHeaders: []string{"Authorization"},
			ExposedHeaders: []string{"X-Request-ID"}, AllowCredentials: false, MaxAgeSeconds: 0,
		},
	}

	e, err := server.New(cfg, zap.NewNop(), verifier, handler.New(devices))
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	return fixture{e: e, devices: devices, userID: userID, token: token}
}

func (f fixture) do(t *testing.T, method, target, token, body string) *httptest.ResponseRecorder {
	t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}

	req := httptest.NewRequestWithContext(t.Context(), method, target, reader)
	if body != "" {
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	}

	if token != "" {
		req.Header.Set(echo.HeaderAuthorization, "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	f.e.ServeHTTP(rec, req)

	return rec
}

func expectProblem(t *testing.T, rec *httptest.ResponseRecorder, status int) string {
	t.Helper()

	if rec.Code != status {
		t.Fatalf("expected %d, got %d: %s", status, rec.Code, rec.Body.String())
	}

	if got := rec.Header().Get(echo.HeaderContentType); got != "application/problem+json" {
		t.Fatalf("expected a problem, got content type %q", got)
	}

	var p struct {
		Status int    `json:"status"`
		Detail string `json:"detail"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil || p.Status != status {
		t.Fatalf("bad problem body %q: %v", rec.Body.String(), err)
	}

	return p.Detail
}

// TestAccess pins the operations that run without an access token (none here)
// and checks that every other route answers 401 without one.
func TestAccess(t *testing.T) {
	t.Parallel()

	spec, err := oapi.GetSpec()
	if err != nil {
		t.Fatalf("GetSpec: %v", err)
	}

	httpservertest.AssertAccess(t, newFixture(t).e, spec, nil)
}

func TestRegisterDevice(t *testing.T) {
	t.Parallel()

	const body = `{"token":"` + expoToken + `","provider":"expo","platform":"ios","app_version":"1.4.0"}`

	t.Run("registers the caller's device", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.devices.EXPECT().
			RegisterPushToken(gomock.Any(), f.userID, deviceID, expoToken, "expo", "ios", "1.4.0").
			Return(nil)

		if rec := f.do(t, http.MethodPut, devicePath, f.token, body); rec.Code != http.StatusNoContent {
			t.Fatalf("expected 204, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("app version is optional", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.devices.EXPECT().
			RegisterPushToken(gomock.Any(), f.userID, deviceID, expoToken, "expo", "android", "").
			Return(nil)

		rec := f.do(t, http.MethodPut, devicePath, f.token,
			`{"token":"`+expoToken+`","provider":"expo","platform":"android"}`)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("expected 204, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("needs a token", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodPut, devicePath, "", body), http.StatusUnauthorized)
	})

	for name, bad := range map[string]string{
		"unknown platform":  `{"token":"` + expoToken + `","provider":"expo","platform":"web"}`,
		"not an expo token": `{"token":"abc","provider":"expo","platform":"ios"}`,
		"missing provider":  `{"token":"` + expoToken + `","platform":"ios"}`,
		"not json":          `{"token":`,
	} {
		t.Run(name+" is rejected before the service", func(t *testing.T) {
			t.Parallel()

			f := newFixture(t)
			expectProblem(t, f.do(t, http.MethodPut, devicePath, f.token, bad), http.StatusBadRequest)
		})
	}

	t.Run("device id must match the spec pattern", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodPut, "/v1/notifications/devices/bad%20id", f.token, body),
			http.StatusBadRequest)
	})

	t.Run("service rejection is a 400 with its message", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.devices.EXPECT().RegisterPushToken(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(),
			gomock.Any(), gomock.Any(), gomock.Any()).
			Return(errs.ErrInvalidInput("token must be a valid Expo push token", errors.New("bad token")))

		detail := expectProblem(t, f.do(t, http.MethodPut, devicePath, f.token, body), http.StatusBadRequest)
		if detail != "token must be a valid Expo push token" {
			t.Fatalf("unexpected detail %q", detail)
		}
	})

	t.Run("internal error hides the cause", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.devices.EXPECT().RegisterPushToken(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(),
			gomock.Any(), gomock.Any(), gomock.Any()).
			Return(errs.ErrInternal("an unexpected error occurred", errors.New("connection refused 10.0.0.7")))

		detail := expectProblem(t, f.do(t, http.MethodPut, devicePath, f.token, body), http.StatusInternalServerError)
		if strings.Contains(detail, "10.0.0.7") {
			t.Fatalf("internal cause leaked: %q", detail)
		}
	})
}

func TestRemoveDevice(t *testing.T) {
	t.Parallel()

	t.Run("removes the caller's device", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.devices.EXPECT().RemoveDevice(gomock.Any(), f.userID, deviceID).Return(nil)

		if rec := f.do(t, http.MethodDelete, devicePath, f.token, ""); rec.Code != http.StatusNoContent {
			t.Fatalf("expected 204, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("needs a token", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		expectProblem(t, f.do(t, http.MethodDelete, devicePath, "", ""), http.StatusUnauthorized)
	})

	t.Run("conflict maps to 409", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.devices.EXPECT().RemoveDevice(gomock.Any(), f.userID, deviceID).
			Return(errs.ErrConstraintViolation("the request conflicts with stored data", errors.New("dup")))

		expectProblem(t, f.do(t, http.MethodDelete, devicePath, f.token, ""), http.StatusConflict)
	})
}

func TestHealth(t *testing.T) {
	t.Parallel()

	httpservertest.AssertHealth(t, newFixture(t).e)
}

func TestSpec(t *testing.T) {
	t.Parallel()

	httpservertest.AssertSpec(t, newFixture(t).e, "../../../../api/openapi.bundled.yaml")
}
