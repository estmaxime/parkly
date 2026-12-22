// Package outbox saves events in the service's own database, in the transaction of
// the change they are about, and sends them to Kafka from there. So an event is sent
// if and only if its change was committed, even when Kafka or the service is down at
// that moment.
//
// A service that uses it has this table in its migrations:
//
//	create table outbox
//	(
//	    id          bigint generated always as identity primary key,
//	    event_id    uuid                     not null,
//	    topic       text                     not null,
//	    key         text                     not null,
//	    request_id  uuid,
//	    payload     bytea                    not null,
//	    created_at  timestamp with time zone not null default now(),
//	    traceparent text
//	);
package outbox

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	"github.com/estmaxime/parkly/services/shared/kafka"
	"github.com/estmaxime/parkly/services/shared/logger"
	"github.com/estmaxime/parkly/services/shared/observability"
	"github.com/estmaxime/parkly/services/shared/storage/postgres"
)

const insertQuery = `insert into outbox (event_id, topic, key, request_id, payload, traceparent) values ($1, $2, $3, $4, $5, $6)`

var errNoTx = errors.New("an event can only be saved inside WithinTx")

// Store saves events.
type Store struct {
	db *postgres.DB
}

// NewStore returns a Store on the service's database.
func NewStore(db *postgres.DB) *Store {
	return &Store{db: db}
}

// Add saves event in the transaction that ctx carries (postgres.DB.WithinTx), and fails
// without one. Its topic comes from the message; events with the same key are sent in the
// order they were added.
//
// That is the order of the changes only if the transaction has locked the changed row
// first: of two transactions that lock nothing, the one that added first may commit last.
func (s *Store) Add(ctx context.Context, key string, event proto.Message) error {
	if !s.db.HasTx(ctx) {
		return errNoTx
	}

	topic, err := kafka.TopicOf(event)
	if err != nil {
		return err
	}

	payload, err := proto.Marshal(event)
	if err != nil {
		return fmt.Errorf("encode the event: %w", err)
	}

	var requestID *uuid.UUID
	if id, ok := logger.RequestIDFromCtx(ctx); ok {
		requestID = &id
	}

	// The event is sent later, by the relay, but in the trace of the change.
	var traceParent *string
	if parent := observability.TraceParent(ctx); parent != "" {
		traceParent = &parent
	}

	if _, err := s.db.Exec(
		ctx, insertQuery, uuid.Must(uuid.NewV7()), topic, key, requestID, payload, traceParent,
	); err != nil {
		return fmt.Errorf("save the event: %w", err)
	}

	return nil
}
