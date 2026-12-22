package httpserver_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/estmaxime/parkly/services/shared/httpserver"
	"github.com/estmaxime/parkly/services/shared/httpserver/httpservertest"
)

var errNoDatabase = errors.New("dial tcp 10.0.0.3:5432: connection refused")

// newHealthServer returns a server with the health endpoints and one route, and what it logs.
func newHealthServer(checks ...httpserver.Check) (*echo.Echo, *observer.ObservedLogs) {
	core, logs := observer.New(zap.InfoLevel)
	l := zap.New(core)

	e := httpserver.New(testConfig(), l, nil)
	httpserver.RegisterHealth(e, l, checks...)
	e.GET("/v1/things", func(c echo.Context) error { return c.NoContent(http.StatusNoContent) })

	return e, logs
}

func get(ctx context.Context, e *echo.Echo, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, target, nil))

	return rec
}

func TestHealth(t *testing.T) {
	t.Parallel()

	e, _ := newHealthServer(httpserver.Check{Name: "postgres", Run: func(context.Context) error { return nil }})

	httpservertest.AssertHealth(t, e)
}

// An outage makes the service not ready, but never not alive: Kubernetes would restart it.
func TestHealth_Outage(t *testing.T) {
	t.Parallel()

	var down error

	e, logs := newHealthServer(
		httpserver.Check{Name: "first", Run: func(context.Context) error { return nil }},
		httpserver.Check{Name: "postgres", Run: func(context.Context) error { return down }},
	)

	down = errNoDatabase

	for range 3 {
		p := decodeProblem(t, get(t.Context(), e, httpserver.ReadinessPath), http.StatusServiceUnavailable)
		if p.Detail != "postgres is not available." {
			t.Fatalf("unexpected detail %q", p.Detail)
		}
	}

	if rec := get(t.Context(), e, httpserver.LivenessPath); rec.Code != http.StatusOK {
		t.Fatalf("liveness during the outage: got %d, want 200", rec.Code)
	}

	down = nil

	for range 2 {
		if rec := get(t.Context(), e, httpserver.ReadinessPath); rec.Code != http.StatusOK {
			t.Fatalf("after the outage: got %d, want 200", rec.Code)
		}
	}

	// One line when it starts, with the cause, and one when it ends.
	messages := make([]string, 0, logs.Len())
	for _, entry := range logs.All() {
		messages = append(messages, entry.Message)
	}

	if got := strings.Join(messages, ", "); got != "not ready, ready again" {
		t.Fatalf("logged %q", got)
	}

	if got := logs.All()[0].ContextMap()["error"]; got != errNoDatabase.Error() {
		t.Fatalf("logged the cause %v", got)
	}
}

// A database that doesn't answer is as good as none.
func TestHealth_CheckTimesOut(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		e, _ := newHealthServer(httpserver.Check{Name: "postgres", Run: func(ctx context.Context) error {
			<-ctx.Done()

			return ctx.Err()
		}})

		started := time.Now()

		decodeProblem(t, get(t.Context(), e, httpserver.ReadinessPath), http.StatusServiceUnavailable)

		if took := time.Since(started); took != 2*time.Second {
			t.Fatalf("answered after %s, want 2s", took)
		}
	})
}

// Probes come every few seconds and would drown everything else.
func TestHealth_IsNotLogged(t *testing.T) {
	t.Parallel()

	e, logs := newHealthServer()

	get(t.Context(), e, httpserver.LivenessPath)
	get(t.Context(), e, httpserver.ReadinessPath)

	if n := logs.Len(); n != 0 {
		t.Fatalf("health requests wrote %d log lines: %v", n, logs.All())
	}

	get(t.Context(), e, "/v1/things")

	if n := logs.FilterMessage("http request").Len(); n != 1 {
		t.Fatalf("an ordinary request wrote %d log lines, want 1", n)
	}
}
