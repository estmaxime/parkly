package kafka

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/estmaxime/parkly/services/shared/logger"
)

// Subscription is a topic a Consumer reads and what it does with its events. On makes one.
type Subscription struct {
	desc   protoreflect.MessageDescriptor
	handle func(ctx context.Context, msg Message) error
}

// On subscribes to the topic of the event type T and gives its events to handle.
//
// handle may get an event more than once, so doing it again must be harmless. When
// it returns an error the event is tried again until it succeeds, and the later
// events of the same partition wait: that keeps their order. An error that trying
// again can't fix must be wrapped with Permanent.
//
// The sender may be newer: handle must pass an event kind it doesn't know to SkipUnknown.
func On[T proto.Message](handle func(ctx context.Context, meta Meta, event T) error) Subscription {
	var zero T

	return Subscription{
		desc: zero.ProtoReflect().Descriptor(),
		handle: func(ctx context.Context, msg Message) error {
			event, ok := zero.ProtoReflect().New().Interface().(T)
			if !ok {
				return Permanent(errWrongType)
			}

			if err := proto.Unmarshal(msg.Value, event); err != nil {
				return Permanent(fmt.Errorf("decode the event: %w", err))
			}

			return handle(ctx, msg.Meta, event)
		},
	}
}

// SkipUnknown logs that an event of a kind this service doesn't know was skipped. Its
// nil error lets the consumer go on.
func SkipUnknown(ctx context.Context) error {
	if l, ok := logger.FromCtx(ctx); ok {
		l.Warn("kafka consumer: skipping an event of an unknown kind")
	}

	return nil
}

var errWrongType = errors.New("the event has another type than its topic")

// permanentError marks an error that trying again can't fix.
type permanentError struct{ err error }

func (e *permanentError) Error() string { return e.err.Error() }

func (e *permanentError) Unwrap() error { return e.err }

// ErrorType names the error in metrics and traces.
func (e *permanentError) ErrorType() string { return "permanent" }

// Permanent marks err as one that trying the event again can't fix, such as an id
// that isn't a UUID. The consumer puts the event on its dead-letter topic and goes
// on with the next one. A nil err stays nil.
func Permanent(err error) error {
	if err == nil {
		return nil
	}

	return &permanentError{err: err}
}

// PermanentIf is Permanent when err is one of targets, and err as it is otherwise. Use it for
// errors that mean the data itself is refused, such as a value the database doesn't allow.
func PermanentIf(err error, targets ...error) error {
	for _, target := range targets {
		if errors.Is(err, target) {
			return Permanent(err)
		}
	}

	return err
}

// IsPermanent reports whether err was marked with Permanent.
func IsPermanent(err error) bool {
	var permanent *permanentError

	return errors.As(err, &permanent)
}
