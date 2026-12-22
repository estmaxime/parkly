package httpservertest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/labstack/echo/v4"

	"github.com/estmaxime/parkly/services/shared/httpserver"
)

// AssertSpec fails t unless h serves the contract in file (the service's
// api/openapi.bundled.yaml) at httpserver.SpecPath, complete and without a token.
func AssertSpec(t *testing.T, h http.Handler, file string) {
	t.Helper()

	contract, err := openapi3.NewLoader().LoadFromFile(file)
	if err != nil {
		t.Fatalf("load %s: %v", file, err)
	}

	want, err := json.Marshal(contract)
	if err != nil {
		t.Fatalf("encode %s: %v", file, err)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, httpserver.SpecPath, nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: got %d, want 200: %s", httpserver.SpecPath, rec.Code, rec.Body.String())
	}

	if got := rec.Header().Get(echo.HeaderContentType); got != echo.MIMEApplicationJSON {
		t.Errorf("GET %s: got content type %q, want %q", httpserver.SpecPath, got, echo.MIMEApplicationJSON)
	}

	got := decodeObject(t, rec.Body.Bytes())
	for key, value := range decodeObject(t, want) {
		if !reflect.DeepEqual(got[key], value) {
			t.Errorf("GET %s: %q is not what %s has", httpserver.SpecPath, key, file)
		}
	}
}

func decodeObject(t *testing.T, body []byte) map[string]any {
	t.Helper()

	var object map[string]any
	if err := json.Unmarshal(body, &object); err != nil {
		t.Fatalf("decode spec: %v", err)
	}

	return object
}
