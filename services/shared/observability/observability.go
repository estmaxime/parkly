// Package observability sets up a service's traces and metrics, and holds the
// instrumentation no library provides: the HTTP server, Kafka messages, the outbox and
// background work.
//
// Traces are pushed over OTLP; metrics are read by Prometheus from /metrics. Both go through
// OpenTelemetry's global providers, so code that records something needs nothing passed in,
// and does nothing in a test. The Postgres, Redis and gRPC packages next to this one plug in
// their own OpenTelemetry libraries.
//
// A metric's attributes must have few values: a route, a status, an outcome. An id, an email
// or a raw path makes a new time series for every value.
package observability

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.uber.org/zap"

	otelprom "go.opentelemetry.io/otel/exporters/prometheus"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
)

const (
	// scope names this package as the source of what it records.
	scope = "github.com/estmaxime/parkly/services/shared/observability"

	namespace = "parkly"

	// flushTimeout bounds sending the last spans, so a trace backend that is down doesn't use
	// up a service's shutdown time.
	flushTimeout = 5 * time.Second
)

// Telemetry is a service's running traces and metrics.
type Telemetry struct {
	traces  *sdktrace.TracerProvider
	metrics *sdkmetric.MeterProvider
	server  *metricsServer
}

// Setup starts the traces and metrics of a service and makes them OpenTelemetry's global
// ones. Call it before anything that records them is used, and Shutdown at the very end.
//
// It doesn't connect to the trace backend, so a service starts whether or not that is up. A
// metrics port that is taken is only logged, because it happens with several services on one
// machine.
func Setup(ctx context.Context, cfg Config, service string, l *zap.Logger) (*Telemetry, error) {
	res, err := newResource(ctx, service, cfg.Environment)
	if err != nil {
		return nil, err
	}

	traces, err := newTracerProvider(ctx, cfg.Tracing, res)
	if err != nil {
		return nil, err
	}

	registry := prometheus.NewRegistry()

	metrics, err := newMeterProvider(registry, res)
	if err != nil {
		return nil, err
	}

	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) {
		l.Warn("telemetry: something was not recorded", zap.Error(err))
	}))
	// Baggage is left out: a service would pass on whatever a caller put there.
	otel.SetTextMapPropagator(propagation.TraceContext{})
	otel.SetTracerProvider(traces)
	otel.SetMeterProvider(metrics)

	return &Telemetry{traces: traces, metrics: metrics, server: serveMetrics(ctx, cfg.Metrics, registry, l)}, nil
}

// Shutdown sends the spans that are left and stops serving metrics.
func (t *Telemetry) Shutdown(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, flushTimeout)
	defer cancel()

	if err := errors.Join(t.server.shutdown(ctx), t.traces.Shutdown(ctx), t.metrics.Shutdown(ctx)); err != nil {
		return fmt.Errorf("shut down telemetry: %w", err)
	}

	return nil
}

// newResource describes the running service. OTEL_RESOURCE_ATTRIBUTES can add to it and
// replace parts of it, such as service.version with the image's tag.
func newResource(ctx context.Context, service, environment string) (*resource.Resource, error) {
	res, err := resource.New(ctx,
		resource.WithHost(),
		resource.WithProcessRuntimeVersion(),
		resource.WithTelemetrySDK(),
		resource.WithAttributes(
			semconv.ServiceName(service),
			semconv.ServiceNamespace(namespace),
			semconv.ServiceVersion(buildVersion()),
			semconv.DeploymentEnvironmentNameKey.String(environment),
		),
		resource.WithFromEnv(), // last, so that it wins
	)
	if err != nil {
		return nil, fmt.Errorf("describe the service: %w", err)
	}

	return res, nil
}

// buildVersion is the git commit Go stamped into the binary. An image is built without the
// git directory, so there it is unknown.
func buildVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" {
				return setting.Value
			}
		}
	}

	return "unknown"
}

func newTracerProvider(
	ctx context.Context, cfg TracingConfig, res *resource.Resource,
) (*sdktrace.TracerProvider, error) {
	if cfg.OTLPEndpoint == "" {
		// Trace ids still exist, so log lines of one request can be found by one.
		return sdktrace.NewTracerProvider(sdktrace.WithResource(res), sdktrace.WithSampler(sdktrace.NeverSample())), nil
	}

	exporter, err := otlptracegrpc.New(ctx, otlptracegrpc.WithEndpointURL(cfg.OTLPEndpoint))
	if err != nil {
		return nil, fmt.Errorf("create the trace exporter: %w", err)
	}

	return sdktrace.NewTracerProvider(
		sdktrace.WithResource(res),
		sdktrace.WithBatcher(exporter),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(cfg.SampleRatio))),
	), nil
}

// newMeterProvider collects into registry, along with what the Go runtime and the process
// report about themselves.
func newMeterProvider(registry *prometheus.Registry, res *resource.Resource) (*sdkmetric.MeterProvider, error) {
	for _, collector := range []prometheus.Collector{
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}), //nolint:exhaustruct // the defaults: this process
	} {
		if err := registry.Register(collector); err != nil {
			return nil, fmt.Errorf("register the runtime metrics: %w", err)
		}
	}

	exporter, err := otelprom.New(otelprom.WithRegisterer(registry), otelprom.WithoutScopeInfo())
	if err != nil {
		return nil, fmt.Errorf("create the metrics exporter: %w", err)
	}

	return sdkmetric.NewMeterProvider(
		sdkmetric.WithResource(res), sdkmetric.WithReader(exporter), sdkmetric.WithView(durationViews()...),
	), nil
}

// durationViews replaces the buckets that libraries chose for the durations of calls inside
// the cluster. For SQL they have nothing between 1 and 5 ms, where most statements are, and
// for gRPC there are 41 of them, each one a time series for every method and status.
func durationViews() []sdkmetric.View {
	views := make([]sdkmetric.View, 0, 2)

	for _, name := range []string{"db.client.operation.duration", "rpc.*.call.duration"} {
		views = append(views, sdkmetric.NewView(
			sdkmetric.Instrument{Name: name}, //nolint:exhaustruct // matched by the name
			sdkmetric.Stream{ //nolint:exhaustruct // the rest stays as it is
				Aggregation: sdkmetric.AggregationExplicitBucketHistogram{Boundaries: callBuckets(), NoMinMax: false},
			},
		))
	}

	return views
}
