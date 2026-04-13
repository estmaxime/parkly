package handler

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

const readinessTimeout = 3 * time.Second

// Pinger is implemented by any dependency that can report its liveness.
type Pinger interface {
	Ping(ctx context.Context) error
}

type namedPinger struct {
	name   string
	pinger Pinger
}

// HealthHandler serves /health (liveness) and /ready (readiness).
type HealthHandler struct {
	pingers []namedPinger
	l       *zap.Logger
}

func NewHealthHandler(l *zap.Logger, deps map[string]Pinger) *HealthHandler {
	pingers := make([]namedPinger, 0, len(deps))
	for name, p := range deps {
		pingers = append(pingers, namedPinger{name: name, pinger: p})
	}
	return &HealthHandler{pingers: pingers, l: l}
}

// Health is the liveness probe. The process is alive if it can serve HTTP —
// no dependency checks needed.
func (h *HealthHandler) Health(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// Ready is the readiness probe. Pings all registered dependencies concurrently
// and returns 200 only when every check passes; 503 otherwise.
func (h *HealthHandler) Ready(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), readinessTimeout)
	defer cancel()

	type result struct {
		name string
		err  error
	}

	results := make([]result, len(h.pingers))
	var wg sync.WaitGroup

	for i, np := range h.pingers {
		wg.Add(1)
		go func(idx int, np namedPinger) {
			defer wg.Done()
			results[idx] = result{name: np.name, err: np.pinger.Ping(ctx)}
		}(i, np)
	}

	wg.Wait()

	checks := make(map[string]string, len(results))
	allOK := true
	for _, r := range results {
		if r.err != nil {
			checks[r.name] = r.err.Error()
			allOK = false
			h.l.Warn("readiness check failed", zap.String("dep", r.name), zap.Error(r.err))
		} else {
			checks[r.name] = "ok"
		}
	}

	status := "ok"
	code := http.StatusOK
	if !allOK {
		status = "degraded"
		code = http.StatusServiceUnavailable
	}

	return c.JSON(code, map[string]any{
		"status": status,
		"checks": checks,
	})
}
