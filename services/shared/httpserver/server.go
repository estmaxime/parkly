// Package httpserver builds the Echo server every service exposes its
// generated OpenAPI routes on: traces, metrics and a log line for every request,
// request IDs and per-request loggers, panic recovery, CORS, a body limit,
// RFC 9457 errors, and per-operation auth and request validation derived from
// the service's spec.
package httpserver

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/logger"
	"github.com/estmaxime/parkly/services/shared/observability"
)

// New returns an Echo instance with the middleware every service uses.
// mapErr translates the service's own errors into HTTP statuses (see ErrorHandler).
func New(cfg Config, base *zap.Logger, mapErr ErrorMapper) *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.HTTPErrorHandler = ErrorHandler(base, mapErr)

	e.Use(
		exceptHealth(observability.HTTPServer(base)),
		requestContext(base),
		middleware.RecoverWithConfig(middleware.RecoverConfig{ //nolint:exhaustruct // echo fills in the rest
			LogErrorFunc: logPanic(base),
			// Returns the error instead of answering it here, so the request's log line and span have it.
			DisableErrorHandler: true,
		}),
		middleware.CORSWithConfig(middleware.CORSConfig{ //nolint:exhaustruct // echo fills in the rest
			AllowOrigins:     cfg.CORS.AllowedOrigins,
			AllowMethods:     cfg.CORS.AllowedMethods,
			AllowHeaders:     cfg.CORS.AllowedHeaders,
			ExposeHeaders:    cfg.CORS.ExposedHeaders,
			AllowCredentials: cfg.CORS.AllowCredentials,
			MaxAge:           cfg.CORS.MaxAgeSeconds,
		}),
		middleware.BodyLimit(cfg.BodyLimit),
	)

	return e
}

// requestContext gives every request an ID, taken from an incoming X-Request-ID
// when it is a UUID (Envoy sets one) and generated otherwise, echoes it in the
// response, and puts a logger tagged with it in the request context.
func requestContext(base *zap.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			requestID, err := uuid.Parse(c.Request().Header.Get(echo.HeaderXRequestID))
			if err != nil {
				requestID = uuid.New()
			}

			c.Response().Header().Set(echo.HeaderXRequestID, requestID.String())

			ctx := logger.WithCtx(c.Request().Context(), base)
			ctx = logger.WithRequestID(ctx, requestID)
			c.SetRequest(c.Request().WithContext(ctx))

			// A client reports a problem with this ID, so its trace must be found by it.
			trace.SpanFromContext(ctx).SetAttributes(attribute.Stringer("request_id", requestID))

			return next(c)
		}
	}
}

// logPanic logs where a handler panicked. The error becomes a 500 like any other.
func logPanic(base *zap.Logger) middleware.LogErrorFunc {
	return func(c echo.Context, err error, stack []byte) error {
		l, ok := logger.FromCtx(c.Request().Context())
		if !ok {
			l = base
		}

		// The stack is the handler's, not this function's.
		l.WithOptions(zap.AddStacktrace(zap.FatalLevel)).
			Error("panic in a handler", zap.Error(err), zap.ByteString("stack", stack))

		return err
	}
}

// Server runs an http.Handler with the timeouts from Config.
type Server struct {
	srv *http.Server
}

// NewServer returns a Server for handler; call Run to start it.
func NewServer(cfg Config, handler http.Handler) *Server {
	return &Server{
		srv: &http.Server{
			Addr:              net.JoinHostPort(cfg.Host, cfg.Port),
			Handler:           handler,
			ReadHeaderTimeout: cfg.RWTimeout,
			ReadTimeout:       cfg.RWTimeout,
			WriteTimeout:      cfg.RWTimeout,
			IdleTimeout:       cfg.IdleTimeout,
		},
	}
}

// Run serves until Shutdown is called, which makes it return nil.
func (s *Server) Run() error {
	err := s.srv.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve http: %w", err)
	}

	return nil
}

// Shutdown stops accepting requests and waits for the running ones until ctx ends.
func (s *Server) Shutdown(ctx context.Context) error {
	if err := s.srv.Shutdown(ctx); err != nil {
		return fmt.Errorf("shut down http server: %w", err)
	}

	return nil
}
