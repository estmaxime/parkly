package httpserver_test

import (
	"context"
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

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/httpserver"
)

const testSpec = `
openapi: 3.0.3
info: {title: test, version: "1"}
security: [{bearerAuth: []}]
paths:
  /v1/things:
    get:
      operationId: listThings
      security: []
      parameters:
        - {name: limit, in: query, schema: {type: integer, minimum: 1, maximum: 100, default: 20}}
      responses: {"200": {description: ok}}
    post:
      operationId: createThing
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [name]
              additionalProperties: false
              properties:
                name: {type: string, minLength: 1, maxLength: 5}
      responses: {"201": {description: ok}}
  /v1/things/{thing_id}:
    get:
      operationId: getThing
      security: [{}, {bearerAuth: []}]
      parameters:
        - {name: thing_id, in: path, required: true, schema: {type: string, format: uuid}}
      responses: {"200": {description: ok}}
  /v1/admin/things:
    get:
      operationId: adminCountThings
      tags: [admin]
      responses: {"200": {description: ok}}
  /v1/things/ws:
    get:
      operationId: openThingSocket
      security: [{queryToken: []}]
      responses: {"101": {description: upgraded}}
components:
  securitySchemes:
    bearerAuth: {type: http, scheme: bearer, bearerFormat: JWT}
    queryToken: {type: apiKey, in: query, name: token}
`

var (
	errThingMissing = errors.New("thing missing")
	errBoom         = errors.New("database exploded at 10.0.0.3")
)

type problemBody struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail"`
	Instance string `json:"instance"`
}

type fixture struct {
	e          *echo.Echo
	userToken  string
	adminToken string
}

func loadSpec(t *testing.T, doc string) *openapi3.T {
	t.Helper()

	spec, err := openapi3.NewLoader().LoadFromData([]byte(doc))
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}

	return spec
}

func newFixture(t *testing.T) fixture {
	t.Helper()

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	signer, err := auth.NewSigner("k1", priv, "parkly-test", time.Hour)
	if err != nil {
		t.Fatalf("NewSigner: %v", err)
	}

	verifier, err := auth.NewVerifier("parkly-test", map[string]ed25519.PublicKey{"k1": pub})
	if err != nil {
		t.Fatalf("NewVerifier: %v", err)
	}

	userToken, err := signer.Sign(uuid.New(), auth.RoleUser)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	adminToken, err := signer.Sign(uuid.New(), auth.RoleAdmin)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	mws, err := httpserver.OperationMiddlewares(loadSpec(t, testSpec), verifier)
	if err != nil {
		t.Fatalf("OperationMiddlewares: %v", err)
	}

	mapErr := func(err error) (httpserver.Mapped, bool) {
		if errors.Is(err, errThingMissing) {
			return httpserver.Mapped{Status: http.StatusNotFound, Detail: "The thing does not exist."}, true
		}

		return httpserver.Mapped{}, false
	}

	e := httpserver.New(testConfig(), zap.NewNop(), mapErr)

	e.GET("/v1/things", func(c echo.Context) error {
		return c.String(http.StatusOK, "limit="+c.QueryParam("limit"))
	}, mws["listThings"]...)
	e.POST("/v1/things", func(c echo.Context) error {
		var body struct {
			Name string `json:"name"`
		}
		if err := c.Bind(&body); err != nil {
			return err
		}

		return c.String(http.StatusCreated, body.Name)
	}, mws["createThing"]...)
	e.GET("/v1/things/:thing_id", func(c echo.Context) error {
		switch c.Param("thing_id") {
		case "00000000-0000-0000-0000-000000000404":
			return errThingMissing
		case "00000000-0000-0000-0000-000000000500":
			return errBoom
		}

		_, signedIn := auth.UserIDFromContext(c.Request().Context())
		if signedIn {
			return c.String(http.StatusOK, "signed in")
		}

		return c.String(http.StatusOK, "anonymous")
	}, mws["getThing"]...)
	e.GET("/v1/admin/things", func(c echo.Context) error {
		return c.String(http.StatusOK, "3")
	}, mws["adminCountThings"]...)
	e.GET("/v1/things/ws", func(c echo.Context) error {
		return c.String(http.StatusOK, "socket")
	}, mws["openThingSocket"]...)

	return fixture{e: e, userToken: userToken, adminToken: adminToken}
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

func decodeProblem(t *testing.T, rec *httptest.ResponseRecorder, status int) problemBody {
	t.Helper()

	if rec.Code != status {
		t.Fatalf("expected status %d, got %d: %s", status, rec.Code, rec.Body.String())
	}

	if got := rec.Header().Get(echo.HeaderContentType); got != "application/problem+json" {
		t.Fatalf("expected problem content type, got %q", got)
	}

	var p problemBody
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("decode problem: %v", err)
	}

	if p.Status != status || p.Type != "about:blank" || p.Title != http.StatusText(status) {
		t.Fatalf("unexpected problem: %+v", p)
	}

	return p
}

func TestOperations(t *testing.T) {
	t.Parallel()

	ops, err := httpserver.Operations(loadSpec(t, testSpec))
	if err != nil {
		t.Fatalf("Operations: %v", err)
	}

	type want struct {
		access httpserver.Access
		param  string
		admin  bool
	}

	expected := map[string]want{
		"adminCountThings": {access: httpserver.AccessRequired, admin: true},
		"createThing":      {access: httpserver.AccessRequired},
		"getThing":         {access: httpserver.AccessOptional},
		"listThings":       {access: httpserver.AccessPublic},
		"openThingSocket":  {access: httpserver.AccessRequired, param: "token"},
	}

	if len(ops) != len(expected) {
		t.Fatalf("expected %d operations, got %d", len(expected), len(ops))
	}

	for _, op := range ops {
		w, ok := expected[op.ID]
		if !ok || op.Access != w.access || op.TokenQueryParam != w.param || op.AdminOnly != w.admin {
			t.Fatalf("unexpected operation %+v", op)
		}
	}
}

func TestOperations_RejectsUnsupportedSecurity(t *testing.T) {
	t.Parallel()

	docs := map[string]string{
		"two schemes together": strings.Replace(testSpec,
			"security: [{queryToken: []}]", "security: [{queryToken: [], bearerAuth: []}]", 1),
		"optional query token": strings.Replace(testSpec,
			"security: [{queryToken: []}]", "security: [{}, {queryToken: []}]", 1),
		"public admin operation": strings.Replace(testSpec,
			"tags: [admin]", "tags: [admin]\n      security: []", 1),
	}

	for name, doc := range docs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if _, err := httpserver.Operations(loadSpec(t, doc)); !errors.Is(err, httpserver.ErrUnsupportedSecurity) {
				t.Fatalf("expected ErrUnsupportedSecurity, got %v", err)
			}
		})
	}
}

func TestServer(t *testing.T) {
	t.Parallel()

	f := newFixture(t)

	t.Run("public operation gets the spec default", func(t *testing.T) {
		t.Parallel()

		rec := f.do(t, http.MethodGet, "/v1/things", "", "")
		if rec.Code != http.StatusOK || rec.Body.String() != "limit=20" {
			t.Fatalf("got %d %q", rec.Code, rec.Body.String())
		}

		if rec.Header().Get(echo.HeaderXRequestID) == "" {
			t.Fatal("expected a request ID in the response")
		}
	})

	t.Run("out of range parameter is 400", func(t *testing.T) {
		t.Parallel()

		p := decodeProblem(t, f.do(t, http.MethodGet, "/v1/things?limit=1000", "", ""), http.StatusBadRequest)
		if !strings.Contains(p.Detail, `"limit"`) || p.Instance != "/v1/things" {
			t.Fatalf("unexpected problem: %+v", p)
		}
	})

	t.Run("required token is checked before validation", func(t *testing.T) {
		t.Parallel()

		decodeProblem(t, f.do(t, http.MethodPost, "/v1/things", "", `{"name":"toolongname"}`), http.StatusUnauthorized)
	})

	t.Run("body is validated against the schema", func(t *testing.T) {
		t.Parallel()

		p := decodeProblem(t, f.do(t, http.MethodPost, "/v1/things", f.userToken, `{"name":"toolongname"}`),
			http.StatusBadRequest)
		if !strings.Contains(p.Detail, "/name") || strings.Contains(p.Detail, "Schema:") {
			t.Fatalf("unexpected detail: %q", p.Detail)
		}
	})

	t.Run("valid body reaches the handler", func(t *testing.T) {
		t.Parallel()

		rec := f.do(t, http.MethodPost, "/v1/things", f.userToken, `{"name":"lamp"}`)
		if rec.Code != http.StatusCreated || rec.Body.String() != "lamp" {
			t.Fatalf("got %d %q", rec.Code, rec.Body.String())
		}
	})

	t.Run("optional token", func(t *testing.T) {
		t.Parallel()

		target := "/v1/things/" + uuid.NewString()
		if rec := f.do(t, http.MethodGet, target, "", ""); rec.Body.String() != "anonymous" {
			t.Fatalf("got %d %q", rec.Code, rec.Body.String())
		}

		if rec := f.do(t, http.MethodGet, target, f.userToken, ""); rec.Body.String() != "signed in" {
			t.Fatalf("got %d %q", rec.Code, rec.Body.String())
		}

		decodeProblem(t, f.do(t, http.MethodGet, target, "expired", ""), http.StatusUnauthorized)
	})

	t.Run("bad path parameter is 400", func(t *testing.T) {
		t.Parallel()

		decodeProblem(t, f.do(t, http.MethodGet, "/v1/things/not-a-uuid", "", ""), http.StatusBadRequest)
	})

	t.Run("admin tag", func(t *testing.T) {
		t.Parallel()

		decodeProblem(t, f.do(t, http.MethodGet, "/v1/admin/things", f.userToken, ""), http.StatusForbidden)

		if rec := f.do(t, http.MethodGet, "/v1/admin/things", f.adminToken, ""); rec.Code != http.StatusOK {
			t.Fatalf("admin got %d", rec.Code)
		}
	})

	t.Run("query token", func(t *testing.T) {
		t.Parallel()

		decodeProblem(t, f.do(t, http.MethodGet, "/v1/things/ws", f.userToken, ""), http.StatusUnauthorized)

		if rec := f.do(t, http.MethodGet, "/v1/things/ws?token="+f.userToken, "", ""); rec.Code != http.StatusOK {
			t.Fatalf("got %d", rec.Code)
		}
	})

	t.Run("mapped service error", func(t *testing.T) {
		t.Parallel()

		p := decodeProblem(t, f.do(t, http.MethodGet, "/v1/things/00000000-0000-0000-0000-000000000404", "", ""),
			http.StatusNotFound)
		if p.Detail != "The thing does not exist." {
			t.Fatalf("unexpected detail %q", p.Detail)
		}
	})

	t.Run("unknown error is 500 without internals", func(t *testing.T) {
		t.Parallel()

		p := decodeProblem(t, f.do(t, http.MethodGet, "/v1/things/00000000-0000-0000-0000-000000000500", "", ""),
			http.StatusInternalServerError)
		if strings.Contains(p.Detail, "10.0.0.3") {
			t.Fatalf("internal error leaked: %q", p.Detail)
		}
	})

	t.Run("unknown route is a problem", func(t *testing.T) {
		t.Parallel()

		decodeProblem(t, f.do(t, http.MethodGet, "/v1/nothing", "", ""), http.StatusNotFound)
	})

	t.Run("body limit", func(t *testing.T) {
		t.Parallel()

		decodeProblem(t, f.do(t, http.MethodPost, "/v1/things", f.userToken, `{"name":"`+strings.Repeat("a", 2048)+`"}`),
			http.StatusRequestEntityTooLarge)
	})
}

func testConfig() httpserver.Config {
	return httpserver.Config{
		Host: "127.0.0.1", Port: "0", RWTimeout: time.Second, IdleTimeout: time.Second, BodyLimit: "1K",
		CORS: httpserver.CORSConfig{
			AllowedOrigins: []string{"*"}, AllowedMethods: []string{"GET"}, AllowedHeaders: []string{"Authorization"},
			ExposedHeaders: []string{"X-Request-ID"}, AllowCredentials: false, MaxAgeSeconds: 0,
		},
	}
}

func TestServer_Logs(t *testing.T) {
	t.Parallel()

	core, logs := observer.New(zap.InfoLevel)
	e := httpserver.New(testConfig(), zap.New(core), func(error) (httpserver.Mapped, bool) { return httpserver.Mapped{}, false })

	e.GET("/panic", func(echo.Context) error { panic("nil map") })
	e.GET("/gone", func(c echo.Context) error { return c.Request().Context().Err() })

	gone, cancel := context.WithCancel(t.Context())
	cancel()

	for name, tc := range map[string]struct {
		ctx      context.Context //nolint:containedctx // the request's
		status   int
		messages []string
	}{
		"/panic": {ctx: t.Context(), status: http.StatusInternalServerError, messages: []string{"panic in a handler", "http request"}},
		// Nobody waits for the answer, so it isn't an error of the service.
		"/gone": {ctx: gone, status: 499, messages: []string{"http request"}},
	} {
		requestID := uuid.NewString()
		req := httptest.NewRequestWithContext(tc.ctx, http.MethodGet, name, nil)
		req.Header.Set(echo.HeaderXRequestID, requestID)

		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != tc.status {
			t.Errorf("%s: status = %d, want %d", name, rec.Code, tc.status)
		}

		lines := logs.Filter(func(line observer.LoggedEntry) bool { return line.ContextMap()["request_id"] == requestID }).All()
		if len(lines) != len(tc.messages) {
			t.Fatalf("%s: log = %+v, want %v", name, lines, tc.messages)
		}

		for i, line := range lines {
			if line.Message != tc.messages[i] {
				t.Errorf("%s: line %d = %q, want %q", name, i, line.Message, tc.messages[i])
			}
		}

		if last := lines[len(lines)-1]; last.ContextMap()["status"] != int64(tc.status) || last.ContextMap()["error"] == nil {
			t.Errorf("%s: the request's line = %v, want its status and cause", name, last.ContextMap())
		}
	}
}
