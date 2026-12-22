package httpservertest

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/estmaxime/parkly/services/shared/httpserver"
)

// AssertHealth fails t unless h answers both health endpoints with 200, without a token.
func AssertHealth(t *testing.T, h http.Handler) {
	t.Helper()

	for _, path := range []string{httpserver.LivenessPath, httpserver.ReadinessPath} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))

		if rec.Code != http.StatusOK {
			t.Errorf("GET %s: got %d, want 200: %s", path, rec.Code, rec.Body.String())
		}
	}
}
