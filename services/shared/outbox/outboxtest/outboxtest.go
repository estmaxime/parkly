// Package outboxtest checks the events a service saves in its outbox, without a database.
package outboxtest

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/pashagolub/pgxmock/v3"
	"google.golang.org/protobuf/proto"

	"github.com/estmaxime/parkly/services/shared/kafka"
	"github.com/estmaxime/parkly/services/shared/outbox"
	"github.com/estmaxime/parkly/services/shared/storage/postgres"
)

// eventIDVersion is the UUID version of an event's id, the primary key of the table its readers keep.
const eventIDVersion = 7

// Saved runs save, which must save exactly one event of the type T with the Store it gets,
// and returns that event and its key. The context it gets carries a transaction.
func Saved[T proto.Message]( //nolint:gocritic,ireturn // the comment names the results; T is the caller's own type
	t *testing.T, save func(ctx context.Context, store *outbox.Store) error,
) (string, T) {
	t.Helper()

	var zero T

	event, ok := zero.ProtoReflect().New().Interface().(T)
	if !ok {
		t.Fatalf("%T isn't a generated message", zero)
	}

	topic, err := kafka.TopicOf(event)
	if err != nil {
		t.Fatalf("read the topic: %v", err)
	}

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("new mock pool: %v", err)
	}
	defer mock.Close()

	var (
		eventID captured[uuid.UUID]
		key     captured[string]
		payload captured[[]byte]
	)

	mock.ExpectBeginTx(postgres.ReadCommitted.TxOptions())
	mock.ExpectExec(`insert into outbox \(event_id, topic, key, request_id, payload, traceparent\)`).
		WithArgs(&eventID, topic, &key, pgxmock.AnyArg(), &payload, pgxmock.AnyArg()).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	mock.ExpectCommit()

	db := &postgres.DB{Pool: mock} //nolint:exhaustruct // the outbox builds no queries

	if err := db.WithinTx(t.Context(), func(ctx context.Context) error { return save(ctx, outbox.NewStore(db)) }); err != nil {
		t.Fatalf("save the event: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("no event was saved: %v", err)
	}

	if eventID.value.Version() != eventIDVersion {
		t.Fatalf("event id %s is not a UUIDv7", eventID.value)
	}

	if err := proto.Unmarshal(payload.value, event); err != nil {
		t.Fatalf("decode the saved event: %v", err)
	}

	return key.value, event
}

// captured is a query argument that accepts any value of type V and keeps it.
type captured[V any] struct{ value V }

// Match implements pgxmock.Argument.
func (c *captured[V]) Match(arg any) bool {
	value, ok := arg.(V)
	if ok {
		c.value = value
	}

	return ok
}
