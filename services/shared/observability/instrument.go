package observability

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// Counter counts what a service does for the business, such as bookings made. A query over
// it answers "how many, and how often does it fail"; the exact numbers are in the database.
type Counter struct {
	counter metric.Int64Counter
}

// NewCounter returns a Counter. name is in OpenTelemetry's style ("parkly.payments"), and
// Prometheus shows it as parkly_payments_total.
func NewCounter(name, description string) Counter {
	return Counter{counter: must(otel.Meter(scope).Int64Counter(name, metric.WithDescription(description)))}
}

// Add counts one. Every combination of attributes is a time series of its own, so never use
// an id or anything else a user can choose.
func (c Counter) Add(ctx context.Context, attributes ...attribute.KeyValue) {
	c.AddN(ctx, 1, attributes...)
}

// AddN counts n.
func (c Counter) AddN(ctx context.Context, n int, attributes ...attribute.KeyValue) {
	c.counter.Add(ctx, int64(n), metric.WithAttributes(attributes...))
}

// must returns an instrument. OpenTelemetry returns one that works along with the error, such
// as a name it doesn't like, so that is only reported.
func must[T any](instrument T, err error) T { //nolint:ireturn // T is the interface OpenTelemetry returns
	if err != nil {
		otel.Handle(err)
	}

	return instrument
}

// requestBuckets are the bounds, in seconds, that OpenTelemetry's conventions give for the
// duration of a request or a message.
func requestBuckets() []float64 {
	return []float64{0.005, 0.01, 0.025, 0.05, 0.075, 0.1, 0.25, 0.5, 0.75, 1, 2.5, 5, 7.5, 10}
}

// callBuckets are bounds, in seconds, for a call that stays in the cluster: a SQL statement or
// a gRPC call.
func callBuckets() []float64 {
	return []float64{0.0005, 0.001, 0.0025, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5}
}

// waitBuckets are bounds, in seconds, for something that waits: normally less than a second,
// and hours when something is broken.
func waitBuckets() []float64 {
	return []float64{0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60, 300, 900, 3600, 14400}
}
