package observability

import (
	"context"
	"strconv"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
)

// traceParentKey names the W3C header that carries a trace from one service to the next.
const traceParentKey = "traceparent"

// TraceParent returns the trace ctx is in as a W3C traceparent, to store next to work that is
// done later, or "" outside a trace.
func TraceParent(ctx context.Context) string {
	carrier := propagation.MapCarrier{}
	propagation.TraceContext{}.Inject(ctx, carrier)

	return carrier.Get(traceParentKey)
}

// WithTraceParent returns a copy of ctx in the trace that TraceParent returned. An empty or
// invalid one changes nothing.
func WithTraceParent(ctx context.Context, traceParent string) context.Context {
	return ExtractTrace(ctx, propagation.MapCarrier{traceParentKey: traceParent})
}

// ExtractTrace returns a copy of ctx in the trace that the headers of a message carry, if any.
func ExtractTrace(ctx context.Context, headers propagation.TextMapCarrier) context.Context {
	return propagation.TraceContext{}.Extract(ctx, headers)
}

// MessageProducer traces and counts the messages a service sends.
type MessageProducer struct {
	tracer trace.Tracer
	sent   metric.Int64Counter
}

// NewMessageProducer returns a MessageProducer.
func NewMessageProducer() *MessageProducer {
	return &MessageProducer{
		tracer: otel.Tracer(scope),
		sent: must(otel.Meter(scope).Int64Counter("messaging.client.sent.messages",
			metric.WithUnit("{message}"), metric.WithDescription("Number of messages sent, or not sent because of an error."))),
	}
}

// Start begins sending a message, and puts its trace into headers for the consumer to go on
// with. Give the returned context to End.
func (p *MessageProducer) Start(ctx context.Context, topic, id string, headers propagation.TextMapCarrier) context.Context {
	ctx, _ = p.tracer.Start(ctx, "send "+topic, //nolint:spancheck // End ends it
		trace.WithSpanKind(trace.SpanKindProducer),
		trace.WithAttributes(
			semconv.MessagingSystemNameKafka,
			semconv.MessagingOperationTypeSend,
			semconv.MessagingOperationName("send"),
			semconv.MessagingDestinationName(topic),
			semconv.MessagingMessageID(id),
		))

	propagation.TraceContext{}.Inject(ctx, headers)

	return ctx
}

// End records whether the message was sent.
func (p *MessageProducer) End(ctx context.Context, topic string, err error) {
	attributes := []attribute.KeyValue{semconv.MessagingSystemNameKafka, semconv.MessagingDestinationName(topic)}
	if err != nil {
		attributes = append(attributes, semconv.ErrorType(err))
	}

	endSpan(trace.SpanFromContext(ctx), err)
	p.sent.Add(ctx, 1, metric.WithAttributes(attributes...))
}

// ReceivedMessage is a message as a consumer gets it.
type ReceivedMessage struct {
	ID        string
	Topic     string
	Partition int32
	Offset    int64
	Headers   propagation.TextMapCarrier
}

// MessageConsumer traces and measures how a consumer group handles messages.
type MessageConsumer struct {
	group       string
	tracer      trace.Tracer
	meter       metric.Meter
	duration    metric.Float64Histogram
	delay       metric.Float64Histogram
	deadLetters metric.Int64Counter
}

// NewMessageConsumer returns a MessageConsumer for a consumer group.
func NewMessageConsumer(group string) *MessageConsumer {
	meter := otel.Meter(scope)

	return &MessageConsumer{
		group:  group,
		tracer: otel.Tracer(scope),
		meter:  meter,
		duration: must(meter.Float64Histogram("messaging.process.duration",
			metric.WithUnit("s"), metric.WithDescription("Duration of one try to handle a message."),
			metric.WithExplicitBucketBoundaries(requestBuckets()...))),
		delay: must(meter.Float64Histogram("parkly.messaging.delivery.delay",
			metric.WithUnit("s"), metric.WithDescription("Time between an event and the end of handling it."),
			metric.WithExplicitBucketBoundaries(waitBuckets()...))),
		deadLetters: must(meter.Int64Counter("parkly.messaging.dead_letters",
			metric.WithUnit("{message}"), metric.WithDescription("Number of messages put on a dead-letter topic."))),
	}
}

// Start begins one try to handle a message, in the trace of the change it is about. Call the
// EndFunc when it is over.
func (c *MessageConsumer) Start(ctx context.Context, msg ReceivedMessage) (context.Context, EndFunc) {
	started := time.Now()

	// One trace shows a request and everything it caused. A message is handled alone, so its
	// sender can be the parent; only a batch would need links instead.
	ctx, span := c.tracer.Start(ExtractTrace(ctx, msg.Headers), "process "+msg.Topic, //nolint:spancheck // the EndFunc ends it
		trace.WithSpanKind(trace.SpanKindConsumer),
		trace.WithAttributes(c.attributes(msg.Topic)...),
		trace.WithAttributes(
			semconv.MessagingOperationTypeProcess,
			semconv.MessagingOperationName("process"),
			semconv.MessagingMessageID(msg.ID),
			semconv.MessagingDestinationPartitionID(strconv.Itoa(int(msg.Partition))),
			semconv.KafkaOffset(int(msg.Offset)),
		))

	return ctx, func(err error) { //nolint:spancheck // see above
		attributes := c.attributes(msg.Topic)
		if err != nil {
			attributes = append(attributes, semconv.ErrorType(err))
		}

		endSpan(span, err)
		c.duration.Record(ctx, time.Since(started).Seconds(), metric.WithAttributes(attributes...))
	}
}

// Handled records how long after it happened an event was handled.
func (c *MessageConsumer) Handled(ctx context.Context, topic string, occurredAt time.Time) {
	c.delay.Record(ctx, time.Since(occurredAt).Seconds(), metric.WithAttributes(c.attributes(topic)...))
}

// DeadLettered counts a message that can't be handled.
func (c *MessageConsumer) DeadLettered(ctx context.Context, topic string) {
	c.deadLetters.Add(ctx, 1, metric.WithAttributes(c.attributes(topic)...))
}

// ObserveLag reports how far the group is behind on the partitions this instance has. read
// calls observe for each; it runs whenever metrics are read, until the returned function is
// called.
func (c *MessageConsumer) ObserveLag(read func(observe func(topic string, partition int32, messages int64))) func() {
	lag := must(c.meter.Int64ObservableGauge("parkly.messaging.consumer.lag",
		metric.WithUnit("{message}"), metric.WithDescription("Number of messages on a partition that aren't handled yet.")))

	registration := must(c.meter.RegisterCallback(func(_ context.Context, o metric.Observer) error {
		read(func(topic string, partition int32, messages int64) {
			o.ObserveInt64(lag, messages, metric.WithAttributes(append(c.attributes(topic),
				semconv.MessagingDestinationPartitionID(strconv.Itoa(int(partition))))...))
		})

		return nil
	}, lag))

	return unregister(registration)
}

// attributes returns the ones every record of the group has.
func (c *MessageConsumer) attributes(topic string) []attribute.KeyValue {
	return []attribute.KeyValue{
		semconv.MessagingSystemNameKafka,
		semconv.MessagingConsumerGroupName(c.group),
		semconv.MessagingDestinationName(topic),
	}
}
