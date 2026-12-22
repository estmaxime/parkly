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

	"github.com/estmaxime/parkly/services/user/internal/service/dto"
	"github.com/estmaxime/parkly/services/user/internal/service/errs"
	"github.com/estmaxime/parkly/services/user/internal/transport/http/handler"
	"github.com/estmaxime/parkly/services/user/internal/transport/http/oapi"
	"github.com/estmaxime/parkly/services/user/internal/transport/http/server"
	handlermocks "github.com/estmaxime/parkly/services/user/mocks/handler"
)

const deviceID = "parkly-3f1c2a9e-6b0d-4c1e-9a57-2f0e8d4b7c11"

type fixture struct {
	e          *echo.Echo
	auth       *handlermocks.MockAuthService
	accounts   *handlermocks.MockAccountService
	avatars    *handlermocks.MockAvatarService
	admin      *handlermocks.MockAdminService
	userID     uuid.UUID
	token      string
	adminToken string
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

	adminToken, err := signer.Sign(uuid.New(), auth.RoleAdmin)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	ctrl := gomock.NewController(t)
	f := fixture{
		auth:       handlermocks.NewMockAuthService(ctrl),
		accounts:   handlermocks.NewMockAccountService(ctrl),
		avatars:    handlermocks.NewMockAvatarService(ctrl),
		admin:      handlermocks.NewMockAdminService(ctrl),
		userID:     userID,
		token:      token,
		adminToken: adminToken,
	}

	cfg := httpserver.Config{
		Host: "127.0.0.1", Port: "0", RWTimeout: time.Second, IdleTimeout: time.Second, BodyLimit: "1M",
		CORS: httpserver.CORSConfig{
			AllowedOrigins: []string{"*"}, AllowedMethods: []string{"GET"}, AllowedHeaders: []string{"Authorization"},
			ExposedHeaders: []string{"X-Request-ID"}, AllowCredentials: false, MaxAgeSeconds: 0,
		},
	}

	f.e, err = server.New(cfg, zap.NewNop(), verifier, handler.New(f.auth, f.accounts, f.avatars, f.admin))
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	return f
}

// do sends a request with a JSON body (when body isn't empty) and the token (when not empty).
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

	return f.send(req, token)
}

func (f fixture) send(req *http.Request, token string) *httptest.ResponseRecorder {
	if token != "" {
		req.Header.Set(echo.HeaderAuthorization, "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	f.e.ServeHTTP(rec, req)

	return rec
}

func expectStatus(t *testing.T, rec *httptest.ResponseRecorder, status int) {
	t.Helper()

	if rec.Code != status {
		t.Fatalf("expected %d, got %d: %s", status, rec.Code, rec.Body.String())
	}
}

// expectJSON checks the status and decodes the body into a T.
func expectJSON[T any](t *testing.T, rec *httptest.ResponseRecorder, status int) T {
	t.Helper()
	expectStatus(t, rec, status)

	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}

	return v
}

// expectProblem checks the status and that the body is a Problem, and returns its detail.
func expectProblem(t *testing.T, rec *httptest.ResponseRecorder, status int) string {
	t.Helper()
	expectStatus(t, rec, status)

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

func expectDetail(t *testing.T, rec *httptest.ResponseRecorder, status int, want string) {
	t.Helper()

	if got := expectProblem(t, rec, status); got != want {
		t.Fatalf("detail: got %q, want %q", got, want)
	}
}

func testUser(id uuid.UUID) *dto.User {
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	return &dto.User{
		ID:        id,
		Firstname: "Olena",
		Lastname:  "Kovalenko",
		Email:     "olena@example.com",
		Role:      "normal_user",
		HasAvatar: true,
		CreatedAt: created,
		UpdatedAt: created.Add(time.Hour),
	}
}

// TestAccess pins the operations that run without an access token and checks
// that every other route answers 401 without one.
func TestAccess(t *testing.T) {
	t.Parallel()

	spec, err := oapi.GetSpec()
	if err != nil {
		t.Fatalf("GetSpec: %v", err)
	}

	httpservertest.AssertAccess(t, newFixture(t).e, spec,
		[]string{"register", "login", "loginWithGoogle", "refreshTokens", "logout"})
}

func TestUnknownRouteIsAProblem(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	expectProblem(t, f.do(t, http.MethodGet, "/v1/users/me/nothing-here", f.token, ""), http.StatusNotFound)
}

func TestInternalErrorHidesTheCause(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	f.accounts.EXPECT().GetUser(gomock.Any(), f.userID).
		Return(nil, errs.ErrInternal("UserService.GetUser", errors.New("dial tcp 10.0.0.7:5432: refused")))

	detail := expectProblem(t, f.do(t, http.MethodGet, "/v1/users/me", f.token, ""), http.StatusInternalServerError)
	if strings.Contains(detail, "10.0.0.7") || strings.Contains(detail, "UserService") {
		t.Fatalf("internal cause leaked: %q", detail)
	}
}

func TestUnexpectedErrorIs500(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	f.accounts.EXPECT().GetUser(gomock.Any(), f.userID).Return(nil, errors.New("not an app error"))

	expectProblem(t, f.do(t, http.MethodGet, "/v1/users/me", f.token, ""), http.StatusInternalServerError)
}

func TestHealth(t *testing.T) {
	t.Parallel()

	httpservertest.AssertHealth(t, newFixture(t).e)
}

func TestSpec(t *testing.T) {
	t.Parallel()

	httpservertest.AssertSpec(t, newFixture(t).e, "../../../../api/openapi.bundled.yaml")
}
