// Package httpservertest checks a service's HTTP wiring against its spec.
package httpservertest

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/estmaxime/parkly/services/shared/httpserver"
)

var pathParam = regexp.MustCompile(`\{[^}]+\}`)

// AssertAccess fails t unless exactly the operations in wantPublic run
// without a required token (public or optional), and every other operation,
// except those in notServed, answers 401 to a request without one when sent
// through h, from JWTAuth itself. notServed lists operations h doesn't route (hand-written routes
// a test server leaves out). The live check proves the middleware map is
// attached to the real routes, not just derived from the spec.
func AssertAccess(t *testing.T, h http.Handler, spec *openapi3.T, wantPublic []string, notServed ...string) {
	t.Helper()

	ops, err := httpserver.Operations(spec)
	if err != nil {
		t.Fatalf("read operations: %v", err)
	}

	var public []string

	for _, op := range ops {
		if op.Access != httpserver.AccessRequired {
			public = append(public, op.ID)

			continue
		}

		if slices.Contains(notServed, op.ID) {
			continue
		}

		target := pathParam.ReplaceAllString(op.Path, "x")
		req := httptest.NewRequestWithContext(t.Context(), op.Method, target, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s (%s %s) without a token: got %d, want 401", op.ID, op.Method, op.Path, rec.Code)
		}

		// Only JWTAuth sends the challenge: a 401 without it came from the
		// handler, so the route has no auth middleware.
		if op.TokenQueryParam == "" && !strings.HasPrefix(rec.Header().Get("WWW-Authenticate"), "Bearer") {
			t.Errorf("%s (%s %s) answered 401 without JWTAuth's challenge: its auth middleware is missing",
				op.ID, op.Method, op.Path)
		}
	}

	slices.Sort(public)

	want := slices.Clone(wantPublic)
	slices.Sort(want)

	if !slices.Equal(public, want) {
		t.Errorf("operations callable without a token: %v, want %v", public, want)
	}
}
