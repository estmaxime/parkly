package observability

import (
	"context"
	"slices"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
)

// EndFunc ends what a Start began. err is why it failed, or nil.
type EndFunc func(err error)

// Operation traces and measures work that no request, call or event starts, such as a run of
// a background job.
type Operation struct {
	kind       string
	nameKey    attribute.Key
	attributes []attribute.KeyValue
	tracer     trace.Tracer
	duration   metric.Float64Histogram
}

// NewJob returns the Operation of a service's background jobs. Its name in Start is the job's.
func NewJob() *Operation {
	return newOperation("job", "job.name", "parkly.job.duration", "Duration of one run of a background job.")
}

func newOperation(
	kind string, nameKey attribute.Key, metricName, description string, attributes ...attribute.KeyValue,
) *Operation {
	return &Operation{
		kind:       kind,
		nameKey:    nameKey,
		attributes: attributes,
		tracer:     otel.Tracer(scope),
		duration: must(otel.Meter(scope).Float64Histogram(metricName,
			metric.WithUnit("s"), metric.WithDescription(description),
			metric.WithExplicitBucketBoundaries(requestBuckets()...))),
	}
}

// Start begins one operation in a trace of its own, linked to the one ctx is in, if any. Call
// the EndFunc when it is over.
func (o *Operation) Start(ctx context.Context, name string) (context.Context, EndFunc) {
	started, attributes := time.Now(), append(slices.Clone(o.attributes), o.nameKey.String(name))

	options := []trace.SpanStartOption{trace.WithNewRoot(), trace.WithAttributes(attributes...)}
	if trace.SpanContextFromContext(ctx).IsValid() {
		options = append(options, trace.WithLinks(trace.LinkFromContext(ctx)))
	}

	ctx, span := o.tracer.Start(ctx, o.kind+" "+name, options...) //nolint:spancheck // the returned function ends it

	return ctx, func(err error) { //nolint:spancheck // see above
		if err != nil {
			attributes = append(attributes, semconv.ErrorType(err))
		}

		endSpan(span, err)
		o.duration.Record(ctx, time.Since(started).Seconds(), metric.WithAttributes(attributes...))
	}
}

// endSpan ends span, as failed if err isn't nil.
func endSpan(span trace.Span, err error) {
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		span.SetAttributes(semconv.ErrorType(err))
	}

	span.End()
}
