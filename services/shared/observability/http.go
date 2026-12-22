package observability

import (
	"bufio"
	"net"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"

	"github.com/estmaxime/parkly/services/shared/logger"
)

// otherMethod stands for a request method HTTP doesn't define: a client can send any text.
const otherMethod = "_OTHER"

const microsecondsPerMillisecond = 1000

// ExternalTransport traces and measures the requests a client sends to a system that isn't
// ours, such as Stripe or S3. A nil base is http.DefaultTransport.
//
// The trace isn't passed on: it means nothing to them. Signatures in a URL are redacted.
func ExternalTransport(base http.RoundTripper) http.RoundTripper {
	return otelhttp.NewTransport(base,
		otelhttp.WithPropagators(propagation.NewCompositeTextMapPropagator()),
		otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string {
			return r.Method + " " + r.URL.Hostname()
		}),
	)
}

// HTTPServer returns the middleware that gives every request a span, measures it, and writes
// one log line about it. It must be the outermost one, so it sees the final answer. The line
// goes to the logger in the request's context, or else to base.
//
// Every request starts a trace of its own: clients call these servers, and must not choose
// which traces are recorded. A trace the client sent is linked.
//
// A WebSocket's request ends with the handshake. What comes through the socket afterwards is
// traced with an Operation.
//
// The query string is never recorded, because a WebSocket handshake has the token in it.
func HTTPServer(base *zap.Logger) echo.MiddlewareFunc {
	s := newHTTPServer(base)

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			return s.handle(c, next)
		}
	}
}

type httpServer struct {
	base     *zap.Logger
	tracer   trace.Tracer
	duration metric.Float64Histogram
	active   metric.Int64UpDownCounter
}

func newHTTPServer(base *zap.Logger) *httpServer {
	meter := otel.Meter(scope)

	return &httpServer{
		base:   base,
		tracer: otel.Tracer(scope),
		duration: must(meter.Float64Histogram("http.server.request.duration",
			metric.WithUnit("s"), metric.WithDescription("Duration of HTTP server requests."),
			metric.WithExplicitBucketBoundaries(requestBuckets()...))),
		active: must(meter.Int64UpDownCounter("http.server.active_requests",
			metric.WithUnit("{request}"), metric.WithDescription("Number of HTTP server requests being answered."))),
	}
}

func (s *httpServer) handle(c echo.Context, next echo.HandlerFunc) error {
	var err error

	r := s.start(c)

	defer func() { r.finish(c.Response().Status, err) }()

	if c.IsWebSocket() {
		c.Response().Writer = &hijackNotifier{
			ResponseWriter: c.Response().Writer,
			hijacked:       func() { r.finish(http.StatusSwitchingProtocols, nil) },
		}
	}

	if err = next(c); err != nil {
		// Answers now, so that the status is known here. Echo skips an answered error.
		c.Error(err)
	}

	return err
}

// httpRequest is a request being answered.
type httpRequest struct {
	server   *httpServer
	c        echo.Context
	span     trace.Span
	started  time.Time
	method   attribute.KeyValue
	route    string
	finished bool
}

func (s *httpServer) start(c echo.Context) *httpRequest {
	r := &httpRequest{
		server: s, c: c, span: nil, started: time.Now(),
		method: semconv.HTTPRequestMethodKey.String(knownMethod(c.Request().Method)),
		// The route's pattern, never the path itself. It is empty for an unknown one.
		route:    c.Path(),
		finished: false,
	}

	name := r.method.Value.AsString()
	if r.route != "" {
		name += " " + r.route
	}

	ctx := c.Request().Context()
	options := []trace.SpanStartOption{
		trace.WithNewRoot(),
		trace.WithSpanKind(trace.SpanKindServer),
		trace.WithAttributes(r.method, semconv.HTTPRoute(r.route), semconv.URLPath(c.Request().URL.Path)),
	}

	remote := propagation.TraceContext{}.Extract(ctx, propagation.HeaderCarrier(c.Request().Header))
	if caller := trace.SpanContextFromContext(remote); caller.IsValid() {
		options = append(options, trace.WithLinks(trace.Link{SpanContext: caller, Attributes: nil}))
	}

	ctx, r.span = s.tracer.Start(ctx, name, options...) //nolint:spancheck // finish ends it
	c.SetRequest(c.Request().WithContext(ctx))
	s.active.Add(ctx, 1, metric.WithAttributes(r.method))

	return r
}

// finish records the answer, once: a WebSocket's request is finished before its handler is.
func (r *httpRequest) finish(status int, err error) {
	if r.finished {
		return
	}

	r.finished = true

	ctx, elapsed := r.c.Request().Context(), time.Since(r.started)
	attributes := []attribute.KeyValue{r.method, semconv.HTTPRoute(r.route), semconv.HTTPResponseStatusCode(status)}

	// A 4xx is the client's mistake, and no error of this service.
	if status >= http.StatusInternalServerError {
		r.span.SetStatus(codes.Error, "")

		if err != nil {
			r.span.RecordError(err)
		}
	}

	r.span.SetAttributes(semconv.HTTPResponseStatusCode(status))
	r.span.End()
	r.server.duration.Record(ctx, elapsed.Seconds(), metric.WithAttributes(attributes...))
	r.server.active.Add(ctx, -1, metric.WithAttributes(r.method))
	r.log(status, elapsed, err)
}

func (r *httpRequest) log(status int, elapsed time.Duration, err error) {
	l, ok := logger.FromCtx(r.c.Request().Context())
	if !ok {
		l = r.server.base
	}

	level := zapcore.InfoLevel

	switch {
	case status >= http.StatusInternalServerError:
		level = zapcore.ErrorLevel
	case status >= http.StatusBadRequest:
		level = zapcore.WarnLevel
	}

	// Where this line is written says nothing about the request.
	l.WithOptions(zap.WithCaller(false), zap.AddStacktrace(zapcore.FatalLevel)).Log(level, "http request",
		zap.String("method", r.method.Value.AsString()),
		zap.String("route", r.route),
		zap.String("path", r.c.Request().URL.Path),
		zap.Int("status", status),
		zap.Int64("response_bytes", r.c.Response().Size),
		zap.Float64("duration_ms", float64(elapsed.Microseconds())/microsecondsPerMillisecond),
		zap.Error(err),
	)
}

// hijackNotifier calls hijacked when the handler takes the connection over, as a WebSocket
// upgrade does.
type hijackNotifier struct {
	http.ResponseWriter

	hijacked func()
}

// Hijack implements http.Hijacker.
func (n *hijackNotifier) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	conn, rw, err := http.NewResponseController(n.ResponseWriter).Hijack()
	if err == nil {
		n.hijacked()
	}

	return conn, rw, err //nolint:wrapcheck // the caller asked the writer itself
}

// Unwrap lets http.ResponseController reach the writer's other methods.
func (n *hijackNotifier) Unwrap() http.ResponseWriter {
	return n.ResponseWriter
}

func knownMethod(method string) string {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete,
		http.MethodConnect, http.MethodOptions, http.MethodTrace:
		return method
	default:
		return otherMethod
	}
}
