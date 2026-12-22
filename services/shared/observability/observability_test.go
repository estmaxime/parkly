package observability_test

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest"
	"go.uber.org/zap/zaptest/observer"

	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	"github.com/estmaxime/parkly/services/shared/logger"
	"github.com/estmaxime/parkly/services/shared/observability"
)

const (
	callerTraceParent = "00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-01"
	callerTraceID     = "0af7651916cd43dd8448eb211c80319c"
)

var errDown = errors.New("the database is down")

// OpenTelemetry's providers are global, so all tests share these. Each one looks for names
// that only it uses.
var (
	recorder = tracetest.NewSpanRecorder()
	reader   = sdkmetric.NewManualReader()
)

func TestMain(m *testing.M) {
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	otel.SetMeterProvider(sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)))
	os.Exit(m.Run())
}

// endedSpan returns the only ended span called name.
func endedSpan(t *testing.T, name string) sdktrace.ReadOnlySpan {
	t.Helper()

	var found []sdktrace.ReadOnlySpan

	for _, span := range recorder.Ended() {
		if span.Name() == name {
			found = append(found, span)
		}
	}

	if len(found) != 1 {
		t.Fatalf("found %d spans called %q, want 1", len(found), name)
	}

	return found[0]
}

func collect(t *testing.T) metricdata.ResourceMetrics {
	t.Helper()

	var collected metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &collected); err != nil {
		// A test that reads a broken outbox makes every collection report it.
		t.Logf("collect: %v", err)
	}

	return collected
}

// value returns the value of a counter or a gauge, or the count of a histogram, for the
// series that has all the attributes, and whether there is one.
func value(t *testing.T, name string, attributes ...attribute.KeyValue) (float64, bool) {
	t.Helper()

	has := func(set attribute.Set) bool {
		return !slices.ContainsFunc(attributes, func(want attribute.KeyValue) bool {
			got, ok := set.Value(want.Key)

			return !ok || got != want.Value
		})
	}

	for _, scoped := range collect(t).ScopeMetrics {
		for _, m := range scoped.Metrics {
			if m.Name != name {
				continue
			}

			switch data := m.Data.(type) {
			case metricdata.Sum[int64]:
				for _, point := range data.DataPoints {
					if has(point.Attributes) {
						return float64(point.Value), true
					}
				}
			case metricdata.Gauge[int64]:
				for _, point := range data.DataPoints {
					if has(point.Attributes) {
						return float64(point.Value), true
					}
				}
			case metricdata.Gauge[float64]:
				for _, point := range data.DataPoints {
					if has(point.Attributes) {
						return point.Value, true
					}
				}
			case metricdata.Histogram[float64]:
				for _, point := range data.DataPoints {
					if has(point.Attributes) {
						return float64(point.Count), true
					}
				}
			default:
				t.Fatalf("metric %s has an unexpected type %T", name, data)
			}
		}
	}

	return 0, false
}

func wantValue(t *testing.T, want float64, name string, attributes ...attribute.KeyValue) {
	t.Helper()

	if got, ok := value(t, name, attributes...); !ok || got != want {
		t.Errorf("%s%v = %v (found: %t), want %v", name, attributes, got, ok, want)
	}
}

// It isn't parallel, so it is over before the tests that need the providers of TestMain start.
//
//nolint:paralleltest // see above
func TestSetup(t *testing.T) {
	traces, metrics, propagator := otel.GetTracerProvider(), otel.GetMeterProvider(), otel.GetTextMapPropagator()

	t.Cleanup(func() {
		otel.SetTracerProvider(traces)
		otel.SetMeterProvider(metrics)
		otel.SetTextMapPropagator(propagator)
	})

	var lc net.ListenConfig

	lis, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("find a free port: %v", err)
	}

	host, port, err := net.SplitHostPort(lis.Addr().String())
	if err != nil {
		t.Fatalf("split the address: %v", err)
	}

	if err = lis.Close(); err != nil {
		t.Fatalf("close the port: %v", err)
	}

	telemetry, err := observability.Setup(t.Context(), observability.Config{
		Environment: "test",
		Log:         logger.Config{Level: "info", Format: logger.FormatJSON},
		Tracing:     observability.TracingConfig{OTLPEndpoint: "", SampleRatio: 1},
		Metrics:     observability.MetricsConfig{Host: host, Port: port},
	}, "parking-operation", zaptest.NewLogger(t))
	if err != nil {
		t.Fatalf("Setup() = %v", err)
	}

	observability.NewCounter("parkly.setup_test", "A counter.").Add(t.Context(), attribute.String("result", "ok"))

	statement, err := otel.Meter("test").Float64Histogram("db.client.operation.duration", metric.WithUnit("s"))
	if err != nil {
		t.Fatalf("create a histogram: %v", err)
	}

	statement.Record(t.Context(), 0.002)

	// Without a trace backend nothing is recorded, but log lines still get a trace id.
	_, span := otel.Tracer("test").Start(t.Context(), "span")
	if !span.SpanContext().HasTraceID() || span.IsRecording() {
		t.Errorf("without an endpoint a span has a trace id: %t, is recorded: %t", span.SpanContext().HasTraceID(), span.IsRecording())
	}

	span.End()

	body := get(t, "http://"+lis.Addr().String()+"/metrics")
	for _, want := range []string{
		`parkly_setup_test_total{result="ok"} 1`,
		`service_name="parking-operation"`,
		`deployment_environment_name="test"`,
		`db_client_operation_duration_seconds_bucket{le="0.001"} 0`,
		`db_client_operation_duration_seconds_bucket{le="0.0025"} 1`,
		"go_goroutines ",
		"process_cpu_seconds_total ",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/metrics doesn't have %s:\n%s", want, body)
		}
	}

	if err := telemetry.Shutdown(t.Context()); err != nil {
		t.Errorf("Shutdown() = %v", err)
	}
}

func get(t *testing.T, url string) string {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read the answer: %v", err)
	}

	return string(body)
}

// serve answers one request to the route /<name>/:id with handler, and returns the log lines.
func serve(t *testing.T, name string, handler echo.HandlerFunc, change func(r *http.Request)) *observer.ObservedLogs {
	t.Helper()

	core, logs := observer.New(zapcore.InfoLevel)
	e := echo.New()
	e.Use(observability.HTTPServer(zap.New(core)))
	e.GET("/"+name+"/:id", handler)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/"+name+"/42?token=secret", nil)
	if change != nil {
		change(req)
	}

	e.ServeHTTP(httptest.NewRecorder(), req)

	return logs
}

func TestHTTPServer(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		err    error
		status int
		level  zapcore.Level
		code   codes.Code
	}{
		"ok":       {err: nil, status: http.StatusOK, level: zapcore.InfoLevel, code: codes.Unset},
		"rejected": {err: echo.ErrNotFound, status: http.StatusNotFound, level: zapcore.WarnLevel, code: codes.Unset},
		"broken":   {err: errDown, status: http.StatusInternalServerError, level: zapcore.ErrorLevel, code: codes.Error},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			route := "/" + name + "/:id"

			logs := serve(t, name, func(c echo.Context) error {
				if !trace.SpanContextFromContext(c.Request().Context()).IsValid() {
					t.Error("the handler's context is in no trace")
				}

				if tc.err != nil {
					return tc.err
				}

				return c.String(http.StatusOK, "hello")
			}, func(r *http.Request) { r.Header.Set("Traceparent", callerTraceParent) })

			span := endedSpan(t, "GET "+route)
			if span.SpanKind() != trace.SpanKindServer || span.Status().Code != tc.code {
				t.Errorf("span kind = %v, status = %v", span.SpanKind(), span.Status())
			}

			// A client can't choose the trace, only be linked to it.
			links := span.Links()
			if span.Parent().IsValid() || len(links) != 1 || links[0].SpanContext.TraceID().String() != callerTraceID {
				t.Errorf("parent = %v, links = %v", span.Parent(), links)
			}

			for _, kv := range span.Attributes() {
				if strings.Contains(kv.Value.String(), "secret") {
					t.Errorf("the query string is in %s", kv.Key)
				}
			}

			wantValue(t, 1, "http.server.request.duration", attribute.String("http.route", route),
				attribute.String("http.request.method", "GET"), attribute.Int("http.response.status_code", tc.status))

			lines := logs.All()
			if len(lines) != 1 || lines[0].Level != tc.level {
				t.Fatalf("log = %+v, want one line at %v", lines, tc.level)
			}

			fields := lines[0].ContextMap()
			if fields["route"] != route || fields["path"] != "/"+name+"/42" || fields["status"] != int64(tc.status) {
				t.Errorf("log fields = %v", fields)
			}

			if _, ok := fields["error"]; ok != (tc.err != nil) {
				t.Errorf("log fields = %v, want the error only if there is one", fields)
			}
		})
	}
}

// Whatever a client sends, it can't make new time series.
func TestHTTPServer_BoundsLabels(t *testing.T) {
	t.Parallel()

	serve(t, "bounded", func(c echo.Context) error { return c.NoContent(http.StatusOK) }, func(r *http.Request) {
		r.Method = "HACK"
		r.URL.Path = "/no-such-route/4711"
	})

	wantValue(t, 1, "http.server.request.duration", attribute.String("http.route", ""),
		attribute.String("http.request.method", "_OTHER"))

	for _, scoped := range collect(t).ScopeMetrics {
		for _, m := range scoped.Metrics {
			data, ok := m.Data.(metricdata.Histogram[float64])
			if !ok {
				continue
			}

			for _, point := range data.DataPoints {
				if strings.Contains(point.Attributes.Encoded(attribute.DefaultEncoder()), "4711") {
					t.Errorf("%s has the raw path: %v", m.Name, point.Attributes)
				}
			}
		}
	}
}

// The request of a socket is over with the handshake, not when the socket closes.
func TestHTTPServer_EndsAWebSocketRequestAtTheHandshake(t *testing.T) {
	t.Parallel()

	core, logs := observer.New(zapcore.InfoLevel)
	checked := make(chan struct{})

	e := echo.New()
	e.Use(observability.HTTPServer(zap.New(core)))
	e.GET("/socket", func(c echo.Context) error {
		defer close(checked)

		conn, _, err := http.NewResponseController(c.Response()).Hijack()
		if err != nil {
			t.Errorf("Hijack() = %v", err)

			return nil
		}
		defer conn.Close()

		endedSpan(t, "GET /socket")
		wantValue(t, 1, "http.server.request.duration", attribute.String("http.route", "/socket"),
			attribute.Int("http.response.status_code", http.StatusSwitchingProtocols))

		return nil
	})

	srv := httptest.NewServer(e)
	defer srv.Close()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+"/socket", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Upgrade", "websocket")

	if resp, err := http.DefaultClient.Do(req); err == nil { // the handler just hangs up
		resp.Body.Close()
	}

	<-checked
	srv.Close()

	if lines := logs.All(); len(lines) != 1 || lines[0].ContextMap()["status"] != int64(http.StatusSwitchingProtocols) {
		t.Errorf("log = %+v, want one line with status 101", lines)
	}
}

func TestExternalTransport_KeepsTheTraceToItself(t *testing.T) {
	t.Parallel()

	var got http.Header

	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.Header }))
	defer srv.Close()

	ctx, span := otel.Tracer("test").Start(t.Context(), "caller")
	defer span.End()

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, srv.URL+"/photo?X-Amz-Signature=secret", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	client := &http.Client{Transport: observability.ExternalTransport(nil)}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("send the request: %v", err)
	}

	if err = resp.Body.Close(); err != nil {
		t.Fatalf("close the body: %v", err)
	}

	if got.Get("Traceparent") != "" {
		t.Errorf("the trace was sent along: %v", got)
	}

	sent := endedSpan(t, "PUT 127.0.0.1")
	if sent.Parent().SpanID() != span.SpanContext().SpanID() {
		t.Error("the request's span isn't in the caller's trace")
	}

	for _, kv := range sent.Attributes() {
		if strings.Contains(kv.Value.String(), "secret") {
			t.Errorf("a signature is in %s: %s", kv.Key, kv.Value.String())
		}
	}
}

func TestTraceParent(t *testing.T) {
	t.Parallel()

	if got := observability.TraceParent(t.Context()); got != "" {
		t.Errorf("TraceParent() outside a trace = %q", got)
	}

	if got := observability.TraceParent(observability.WithTraceParent(t.Context(), callerTraceParent)); got != callerTraceParent {
		t.Errorf("TraceParent() = %q, want %q", got, callerTraceParent)
	}

	for _, invalid := range []string{"", "nonsense"} {
		if got := observability.TraceParent(observability.WithTraceParent(t.Context(), invalid)); got != "" {
			t.Errorf("TraceParent() after %q = %q", invalid, got)
		}
	}
}

// One trace leads from the change over the message to what handles it.
func TestMessages(t *testing.T) {
	t.Parallel()

	const topic = "parkly.messages-test"

	headers := propagation.MapCarrier{}
	producer, consumer := observability.NewMessageProducer(), observability.NewMessageConsumer("readers")
	onTopic := attribute.String("messaging.destination.name", topic)

	sendCtx := producer.Start(observability.WithTraceParent(t.Context(), callerTraceParent), topic, "id-1", headers)
	producer.End(sendCtx, topic, nil)

	msg := observability.ReceivedMessage{ID: "id-1", Topic: topic, Partition: 2, Offset: 7, Headers: headers}

	ctx, end := consumer.Start(t.Context(), msg)
	if got := trace.SpanContextFromContext(ctx).TraceID().String(); got != callerTraceID {
		t.Errorf("the handler is in trace %s, want %s", got, callerTraceID)
	}

	end(errDown)
	consumer.DeadLettered(ctx, topic)
	consumer.Handled(ctx, topic, time.Now().Add(-time.Minute))

	sent, processed := endedSpan(t, "send "+topic), endedSpan(t, "process "+topic)
	if sent.SpanKind() != trace.SpanKindProducer || processed.SpanKind() != trace.SpanKindConsumer {
		t.Errorf("span kinds = %v and %v", sent.SpanKind(), processed.SpanKind())
	}

	if processed.Parent().SpanID() != sent.SpanContext().SpanID() || processed.Status().Code != codes.Error {
		t.Errorf("parent = %v, status = %v", processed.Parent(), processed.Status())
	}

	wantValue(t, 1, "messaging.client.sent.messages", onTopic)
	wantValue(t, 1, "messaging.process.duration", onTopic, attribute.String("messaging.consumer.group.name", "readers"),
		attribute.String("error.type", "*errors.errorString"))
	wantValue(t, 1, "parkly.messaging.delivery.delay", onTopic)
	wantValue(t, 1, "parkly.messaging.dead_letters", onTopic)

	stop := consumer.ObserveLag(func(observe func(topic string, partition int32, messages int64)) { observe(topic, 2, 13) })

	wantValue(t, 13, "parkly.messaging.consumer.lag", onTopic, attribute.String("messaging.destination.partition.id", "2"))
	stop()

	if _, ok := value(t, "parkly.messaging.consumer.lag", onTopic); ok {
		t.Error("the lag is still reported after it was stopped")
	}
}

func TestOperation(t *testing.T) {
	t.Parallel()

	jobs := observability.NewJob()

	ctx, end := jobs.Start(observability.WithTraceParent(t.Context(), callerTraceParent), "operation test")
	if !trace.SpanFromContext(ctx).IsRecording() {
		t.Error("the job's context has no span")
	}

	end(errDown)

	span := endedSpan(t, "job operation test")
	if span.Parent().IsValid() || len(span.Links()) != 1 || span.Status().Code != codes.Error {
		t.Errorf("parent = %v, links = %v, status = %v", span.Parent(), span.Links(), span.Status())
	}

	wantValue(t, 1, "parkly.job.duration", attribute.String("job.name", "operation test"),
		attribute.String("error.type", "*errors.errorString"))
}

func TestWebSocket(t *testing.T) {
	t.Parallel()

	name := attribute.String("websocket.name", "socket test")
	sockets := observability.NewWebSocket("socket test")

	sockets.Opened(t.Context())
	sockets.Opened(t.Context())
	sockets.Closed(t.Context())
	sockets.Dropped()

	_, end := sockets.StartFrame(t.Context(), "send_message")
	end(nil)

	wantValue(t, 1, "parkly.websocket.connections", name)
	wantValue(t, 1, "parkly.websocket.dropped_frames", name)
	wantValue(t, 1, "parkly.websocket.frame.duration", name, attribute.String("websocket.frame.type", "send_message"))
}

//nolint:paralleltest // while it observes a broken outbox, every collection fails
func TestObserveOutbox(t *testing.T) {
	stop := observability.ObserveOutbox(func(ctx context.Context) (int64, time.Duration, error) {
		if _, ok := ctx.Deadline(); !ok {
			t.Error("the query has no deadline, and Prometheus waits for it")
		}

		return 3, 90 * time.Second, nil
	})

	wantValue(t, 3, "parkly.outbox.pending")
	wantValue(t, 90, "parkly.outbox.oldest.age")
	stop()

	stop = observability.ObserveOutbox(func(context.Context) (int64, time.Duration, error) { return 0, 0, errDown })
	defer stop()

	if _, ok := value(t, "parkly.outbox.pending"); ok {
		t.Error("an outbox that can't be read is reported")
	}
}

func TestCacheLookups(t *testing.T) {
	t.Parallel()

	lookups := observability.NewCacheLookups()
	lookups.Add(t.Context(), "cache_test:4711", observability.CacheHit)
	lookups.Add(t.Context(), "4711", observability.CacheMiss)

	wantValue(t, 1, "parkly.cache.lookups", attribute.String("cache", "cache_test"), attribute.String("result", "hit"))
	wantValue(t, 1, "parkly.cache.lookups", attribute.String("cache", "other"), attribute.String("result", "miss"))
}

func TestSQLSummary(t *testing.T) {
	t.Parallel()

	for statement, want := range map[string]string{
		"select id from bookings where id = $1":                      "SELECT bookings",
		"\n\tSELECT b.id\n\tFROM bookings b JOIN payments p ON true": "SELECT bookings",
		"insert into outbox (event_id) values ($1)":                  "INSERT outbox",
		"INSERT INTO \"users\" (id) VALUES ($1)":                     "INSERT users",
		"update users set name = $1":                                 "UPDATE users",
		"delete from sessions where id = $1":                         "DELETE sessions",
		"select pg_try_advisory_xact_lock(2, 0)":                     "SELECT",
		"with open as (select id from bookings) select * from open":  "WITH bookings",
		"begin isolation level read committed":                       "BEGIN",
		"commit":                                                     "COMMIT",
		"select count(*) from public.outbox":                         "SELECT public.outbox",
		"":                                                           "UNKNOWN",
	} {
		if got := observability.SQLSummary(statement); got != want {
			t.Errorf("SQLSummary(%q) = %q, want %q", statement, got, want)
		}
	}
}
