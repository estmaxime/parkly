package httpserver_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/httpserver"
	"github.com/estmaxime/parkly/services/shared/httpserver/httpservertest"
)

const smallSpec = `openapi: 3.0.3
info: {title: Things, version: 1.0.0}
paths:
  /v1/things:
    get:
      operationId: listThings
      responses:
        '200': {$ref: '#/components/responses/Things'}
components:
  responses:
    Things: {description: The things.}
`

func TestRegisterSpec(t *testing.T) {
	t.Parallel()

	file := filepath.Join(t.TempDir(), "openapi.yaml")
	if err := os.WriteFile(file, []byte(smallSpec), 0o600); err != nil {
		t.Fatalf("write spec: %v", err)
	}

	spec, err := openapi3.NewLoader().LoadFromFile(file)
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}

	e := httpserver.New(testConfig(), zap.NewNop(), nil)

	if rec := get(t.Context(), e, httpserver.SpecPath); rec.Code != http.StatusNotFound {
		t.Fatalf("before RegisterSpec: got %d, want 404", rec.Code)
	}

	if err := httpserver.RegisterSpec(e, spec); err != nil {
		t.Fatalf("RegisterSpec: %v", err)
	}

	httpservertest.AssertSpec(t, e, file)

	// Only reading it is possible.
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, httpserver.SpecPath, nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST: got %d, want 405", rec.Code)
	}
}
