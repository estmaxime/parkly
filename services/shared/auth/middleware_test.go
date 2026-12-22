package auth_test

import (
	"crypto/ed25519"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/estmaxime/parkly/services/shared/auth"
)

type errorBody struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail"`
}

// serve runs mw in front of a handler that records whether it was reached.
func serve(t *testing.T, mw echo.MiddlewareFunc, req *http.Request) (*httptest.ResponseRecorder, echo.Context, bool) {
	t.Helper()

	rec := httptest.NewRecorder()
	c := echo.New().NewContext(req, rec)
	reached := false

	err := mw(func(c echo.Context) error {
		reached = true

		return c.NoContent(http.StatusNoContent)
	})(c)
	if err != nil {
		t.Fatalf("middleware returned error: %v", err)
	}

	return rec, c, reached
}

func assertError(t *testing.T, rec *httptest.ResponseRecorder, status int) {
	t.Helper()

	if rec.Code != status {
		t.Fatalf("expected status %d, got %d", status, rec.Code)
	}

	if got := rec.Header().Get(echo.HeaderContentType); got != "application/problem+json" {
		t.Fatalf("expected error content type, got %q", got)
	}

	var body errorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error body: %v", err)
	}

	if body.Type != "about:blank" || body.Status != status || body.Title != http.StatusText(status) || body.Detail == "" {
		t.Fatalf("unexpected error body: %+v", body)
	}
}

func TestJWTAuth(t *testing.T) {
	t.Parallel()

	pub, priv := newKeyPair(t)
	verifier := newVerifier(t, map[string]ed25519.PublicKey{testKeyID: pub})
	userID := uuid.New()

	token, err := newSigner(t, testKeyID, priv).Sign(userID, auth.RoleOwner)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	testCases := []struct {
		name          string
		header        string
		wantChallenge string
	}{
		{name: "no header", wantChallenge: "Bearer"},
		{name: "basic scheme", header: "Basic dXNlcjpwYXNz", wantChallenge: "Bearer"},
		{name: "empty bearer", header: "Bearer   ", wantChallenge: "Bearer"},
		{name: "invalid token", header: "Bearer not.a.jwt", wantChallenge: `Bearer error="invalid_token"`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/users/me", nil)
			if testCase.header != "" {
				req.Header.Set(echo.HeaderAuthorization, testCase.header)
			}

			rec, _, reached := serve(t, auth.JWTAuth(verifier), req)
			if reached {
				t.Fatal("handler must not run without a valid token")
			}

			assertError(t, rec, http.StatusUnauthorized)

			if got := rec.Header().Get(echo.HeaderWWWAuthenticate); got != testCase.wantChallenge {
				t.Fatalf("expected WWW-Authenticate %q, got %q", testCase.wantChallenge, got)
			}
		})
	}

	t.Run("valid token", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/users/me", nil)
		req.Header.Set(echo.HeaderAuthorization, "bearer "+token)

		rec, c, reached := serve(t, auth.JWTAuth(verifier), req)
		if !reached || rec.Code != http.StatusNoContent {
			t.Fatalf("expected handler to run, reached=%v status=%d", reached, rec.Code)
		}

		gotID, idOK := auth.UserIDFromContext(c.Request().Context())
		gotRole, roleOK := auth.RoleFromContext(c.Request().Context())

		if !idOK || gotID != userID || !roleOK || gotRole != auth.RoleOwner {
			t.Fatalf("unexpected context: id=%v (%v) role=%v (%v)", gotID, idOK, gotRole, roleOK)
		}
	})
}

func TestRequireRole(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		role    *auth.Role
		allowed []auth.Role
		want    bool
	}{
		{name: "matching role", role: new(auth.RoleAdmin), allowed: []auth.Role{auth.RoleAdmin}, want: true},
		{name: "one of several", role: new(auth.RoleOwner), allowed: []auth.Role{auth.RoleAdmin, auth.RoleOwner}, want: true},
		{name: "other role", role: new(auth.RoleUser), allowed: []auth.Role{auth.RoleAdmin}},
		{name: "no role in context", allowed: []auth.Role{auth.RoleAdmin}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), http.MethodDelete, "/v1/admin/users/1", nil)
			if testCase.role != nil {
				req = req.WithContext(auth.WithRole(req.Context(), *testCase.role))
			}

			rec, _, reached := serve(t, auth.RequireRole(testCase.allowed...), req)
			if reached != testCase.want {
				t.Fatalf("expected handler reached=%v, got %v", testCase.want, reached)
			}

			if !testCase.want {
				assertError(t, rec, http.StatusForbidden)
			}
		})
	}
}

func TestOptionalJWTAuth(t *testing.T) {
	t.Parallel()

	pub, priv := newKeyPair(t)
	verifier := newVerifier(t, map[string]ed25519.PublicKey{testKeyID: pub})
	userID := uuid.New()

	token, err := newSigner(t, testKeyID, priv).Sign(userID, auth.RoleUser)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	t.Run("no header runs anonymously", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/parkings/x", nil)

		rec, c, reached := serve(t, auth.OptionalJWTAuth(verifier), req)
		if !reached || rec.Code != http.StatusNoContent {
			t.Fatalf("expected handler to run, reached=%v status=%d", reached, rec.Code)
		}

		if _, ok := auth.UserIDFromContext(c.Request().Context()); ok {
			t.Fatal("anonymous request must carry no user ID")
		}
	})

	t.Run("valid token sets the identity", func(t *testing.T) {
		t.Parallel()

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/parkings/x", nil)
		req.Header.Set(echo.HeaderAuthorization, "Bearer "+token)

		_, c, reached := serve(t, auth.OptionalJWTAuth(verifier), req)

		gotID, ok := auth.UserIDFromContext(c.Request().Context())
		if !reached || !ok || gotID != userID {
			t.Fatalf("expected identity %v, got %v (%v), reached=%v", userID, gotID, ok, reached)
		}
	})

	for name, header := range map[string]string{
		"invalid token": "Bearer not.a.jwt",
		"wrong scheme":  "Basic dXNlcjpwYXNz",
	} {
		t.Run(name+" is rejected", func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/parkings/x", nil)
			req.Header.Set(echo.HeaderAuthorization, header)

			rec, _, reached := serve(t, auth.OptionalJWTAuth(verifier), req)
			if reached {
				t.Fatal("handler must not run with a bad Authorization header")
			}

			assertError(t, rec, http.StatusUnauthorized)
		})
	}
}

func TestJWTAuthFromQuery(t *testing.T) {
	t.Parallel()

	pub, priv := newKeyPair(t)
	verifier := newVerifier(t, map[string]ed25519.PublicKey{testKeyID: pub})
	userID := uuid.New()

	token, err := newSigner(t, testKeyID, priv).Sign(userID, auth.RoleUser)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	testCases := []struct {
		name   string
		target string
		want   int
	}{
		{name: "valid token", target: "/v1/chat/ws?token=" + token, want: http.StatusNoContent},
		{name: "no token", target: "/v1/chat/ws", want: http.StatusUnauthorized},
		{name: "invalid token", target: "/v1/chat/ws?token=not.a.jwt", want: http.StatusUnauthorized},
		{name: "header is not enough", target: "/v1/chat/ws", want: http.StatusUnauthorized},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, testCase.target, nil)
			req.Header.Set(echo.HeaderAuthorization, "Bearer "+token)

			rec, c, reached := serve(t, auth.JWTAuthFromQuery(verifier, "token"), req)
			if testCase.want != http.StatusNoContent {
				if reached {
					t.Fatal("handler must not run without a valid query token")
				}

				assertError(t, rec, testCase.want)

				return
			}

			gotID, ok := auth.UserIDFromContext(c.Request().Context())
			if !reached || !ok || gotID != userID {
				t.Fatalf("expected identity %v, got %v (%v), reached=%v", userID, gotID, ok, reached)
			}
		})
	}
}
