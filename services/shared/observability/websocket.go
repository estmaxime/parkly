package observability

import (
	"context"
	"sync/atomic"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// WebSocket traces and measures the sockets of one protocol, such as "chat".
type WebSocket struct {
	name    attribute.KeyValue
	frames  *Operation
	open    metric.Int64UpDownCounter
	dropped atomic.Int64
}

// NewWebSocket returns a WebSocket. Make one for each protocol, for as long as the service runs.
func NewWebSocket(name string) *WebSocket {
	meter, nameAttribute := otel.Meter(scope), attribute.String("websocket.name", name)

	w := &WebSocket{
		name: nameAttribute,
		frames: newOperation(name, "websocket.frame.type", "parkly.websocket.frame.duration",
			"Duration of handling one frame a client sent.", nameAttribute),
		open: must(meter.Int64UpDownCounter("parkly.websocket.connections",
			metric.WithUnit("{connection}"), metric.WithDescription("Number of open sockets."))),
		dropped: atomic.Int64{},
	}

	must(meter.Int64ObservableCounter("parkly.websocket.dropped_frames",
		metric.WithUnit("{frame}"), metric.WithDescription("Number of frames a client was too slow to take."),
		metric.WithInt64Callback(func(_ context.Context, o metric.Int64Observer) error {
			o.Observe(w.dropped.Load(), metric.WithAttributes(nameAttribute))

			return nil
		})))

	return w
}

// Opened counts a socket that opened. Call Closed when it is closed.
func (w *WebSocket) Opened(ctx context.Context) {
	w.open.Add(ctx, 1, metric.WithAttributes(w.name))
}

// Closed counts a socket that closed.
func (w *WebSocket) Closed(ctx context.Context) {
	w.open.Add(ctx, -1, metric.WithAttributes(w.name))
}

// Dropped counts a frame that wasn't sent, because the client is too far behind.
func (w *WebSocket) Dropped() {
	w.dropped.Add(1)
}

// StartFrame begins handling a frame the client sent. See Operation.Start. frameType must be
// one the protocol has, not just any text from the client.
func (w *WebSocket) StartFrame(ctx context.Context, frameType string) (context.Context, EndFunc) {
	return w.frames.Start(ctx, frameType)
}
