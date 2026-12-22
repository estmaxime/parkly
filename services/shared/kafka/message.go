package kafka

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	eventsv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/events/v1"
)

// The headers of a message.
const (
	headerEventID    = "event-id"
	headerOccurredAt = "occurred-at"
	headerRequestID  = "request-id"
)

var (
	errNoTopic    = errors.New("the message sets no parkly.events.v1.topic option")
	errBadHeaders = errors.New("the message's headers are missing or invalid")
)

// Message is an event as it is sent.
type Message struct {
	Meta

	// Value is the event, a protobuf message.
	Value []byte
	// TraceParent is the trace the change was made in (observability.TraceParent), or "". Only
	// a message to send has it: a consumer's context is in the trace already.
	TraceParent string
}

// Meta is what comes with an event.
type Meta struct {
	// ID is the event's own id. An event that is delivered again has the same one.
	ID uuid.UUID
	// Topic is where the event is sent, and Key what its order is kept for.
	Topic string
	Key   string
	// OccurredAt is when the change was made, not when the event was sent.
	OccurredAt time.Time
	// RequestID is the request that made the change, or uuid.Nil.
	RequestID uuid.UUID
}

// TopicOf returns the topic event is sent to, from its topic option.
func TopicOf(event proto.Message) (string, error) {
	return topicOf(event.ProtoReflect().Descriptor())
}

func topicOf(desc protoreflect.MessageDescriptor) (string, error) {
	topic, ok := proto.GetExtension(desc.Options(), eventsv1.E_Topic).(string)
	if !ok || topic == "" {
		return "", fmt.Errorf("%s: %w", desc.FullName(), errNoTopic)
	}

	return topic, nil
}

// DeadLetterTopic is where a consumer puts the events of topic it can never handle.
func DeadLetterTopic(topic, group string) string {
	return topic + "." + group + ".dlq"
}

// headerCarrier lets OpenTelemetry read and write the headers of a record.
type headerCarrier struct {
	record *kgo.Record
}

var _ propagation.TextMapCarrier = headerCarrier{record: nil}

// Get returns the value of the header key, or "".
func (c headerCarrier) Get(key string) string {
	for _, header := range c.record.Headers {
		if header.Key == key {
			return string(header.Value)
		}
	}

	return ""
}

// Set adds the header key, in place of one that is there.
func (c headerCarrier) Set(key, value string) {
	c.record.Headers = slices.DeleteFunc(c.record.Headers, func(h kgo.RecordHeader) bool { return h.Key == key })
	c.record.Headers = append(c.record.Headers, kgo.RecordHeader{Key: key, Value: []byte(value)})
}

// Keys returns the names of the headers.
func (c headerCarrier) Keys() []string {
	keys := make([]string, 0, len(c.record.Headers))
	for _, header := range c.record.Headers {
		keys = append(keys, header.Key)
	}

	return keys
}

func toRecord(msg Message) *kgo.Record {
	headers := []kgo.RecordHeader{
		{Key: headerEventID, Value: []byte(msg.ID.String())},
		{Key: headerOccurredAt, Value: []byte(msg.OccurredAt.UTC().Format(time.RFC3339Nano))},
	}

	if msg.RequestID != uuid.Nil {
		headers = append(headers, kgo.RecordHeader{Key: headerRequestID, Value: []byte(msg.RequestID.String())})
	}

	return &kgo.Record{ //nolint:exhaustruct // the client fills in the rest
		Topic:   msg.Topic,
		Key:     []byte(msg.Key),
		Value:   msg.Value,
		Headers: headers,
	}
}

func toMessage(record *kgo.Record) (Message, error) {
	msg := Message{
		Meta: Meta{
			ID:         uuid.Nil,
			Topic:      record.Topic,
			Key:        string(record.Key),
			OccurredAt: time.Time{},
			RequestID:  uuid.Nil,
		},
		Value:       record.Value,
		TraceParent: "",
	}

	for _, header := range record.Headers {
		var err error

		switch header.Key {
		case headerEventID:
			msg.ID, err = uuid.ParseBytes(header.Value)
		case headerOccurredAt:
			msg.OccurredAt, err = time.Parse(time.RFC3339Nano, string(header.Value))
		case headerRequestID:
			msg.RequestID, err = uuid.ParseBytes(header.Value)
		}

		if err != nil {
			return Message{}, fmt.Errorf("%w: %s", errBadHeaders, header.Key)
		}
	}

	if msg.ID == uuid.Nil || msg.OccurredAt.IsZero() {
		return Message{}, errBadHeaders
	}

	return msg, nil
}
