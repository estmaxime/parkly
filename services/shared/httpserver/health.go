package httpserver

import (
	"context"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/httpserver/httperror"
)

// Where Kubernetes asks how a service is doing. The paths are outside /v1, so the gateway,
// which routes by prefix, never lets a client reach them. They are not in the services' specs
// for the same reason.
const (
	LivenessPath  = "/health/live"
	ReadinessPath = "/health/ready"
)

// readinessTimeout bounds all checks of one request together. A readiness probe needs a
// longer timeoutSeconds, or it gives up before the answer.
const readinessTimeout = 2 * time.Second

// Check asks whether something the service can't answer requests without is there, such as
// its database.
//
// Leave out what the service can do without (Kafka, a cache) and the other services: one
// that is down must not take the services that call it out of the load balancer too.
type Check struct {
	Name string
	Run  func(ctx context.Context) error
}

// RegisterHealth adds the two health endpoints to e. They take no token.
//
//   - LivenessPath answers 200 while the server answers at all. It checks nothing else,
//     because a restart, which is what failing it leads to, brings no database back.
//   - ReadinessPath answers 200 when every check passes, and otherwise 503 with the name of
//     the first one that doesn't. The cause is only logged, once for each outage.
//
// New leaves both out of the logs, traces and metrics of requests.
func RegisterHealth(e *echo.Echo, l *zap.Logger, checks ...Check) {
	r := &readiness{l: l, checks: checks, failing: atomic.Bool{}}

	e.GET(LivenessPath, healthy)
	e.GET(ReadinessPath, r.handle)
}

type readiness struct {
	l       *zap.Logger
	checks  []Check
	failing atomic.Bool
}

func (r *readiness) handle(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), readinessTimeout)
	defer cancel()

	for _, check := range r.checks {
		if err := check.Run(ctx); err != nil {
			if !r.failing.Swap(true) {
				r.l.Warn("not ready", zap.String("check", check.Name), zap.Error(err))
			}

			//nolint:wrapcheck // httperror's own response writer
			return httperror.Write(c, http.StatusServiceUnavailable, check.Name+" is not available.")
		}
	}

	if r.failing.Swap(false) {
		r.l.Info("ready again")
	}

	return healthy(c)
}

func healthy(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"}) //nolint:wrapcheck // echo's own response writer
}

// exceptHealth runs mw for every request but those to the health endpoints, which Kubernetes
// sends every few seconds.
func exceptHealth(mw echo.MiddlewareFunc) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		wrapped := mw(next)

		return func(c echo.Context) error {
			switch c.Path() {
			case LivenessPath, ReadinessPath:
				return next(c)
			default:
				return wrapped(c)
			}
		}
	}
}
