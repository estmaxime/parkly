package outbox

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/kafka"
	"github.com/estmaxime/parkly/services/shared/observability"
	"github.com/estmaxime/parkly/services/shared/storage/postgres"
)

const (
	// pollInterval is how often the relay looks for new events: about how long one waits.
	pollInterval = 500 * time.Millisecond
	// failurePause is the wait after a failed send, for example while Kafka is down.
	failurePause = 5 * time.Second
	// sendTimeout bounds sending one batch, during which its transaction stays open.
	sendTimeout = 10 * time.Second
	// batchSize is how many events are sent at once.
	batchSize = 100
)

const (
	// lockQuery lets one instance of the service send at a time, which keeps the order.
	// The first number tells the advisory locks of a database apart: 1 is
	// booking-payment's lock on the bookings of a listing.
	lockQuery = `select pg_try_advisory_xact_lock(2, 0)`

	selectQuery = `
select id, event_id, topic, key, request_id, payload, created_at, traceparent
from outbox
order by id
limit $1`

	deleteQuery = `delete from outbox where id = any($1)`

	backlogQuery = `select count(*), min(created_at) from outbox`
)

// Publisher sends messages in order. *kafka.Producer is one.
type Publisher interface {
	Publish(ctx context.Context, msgs ...kafka.Message) error
}

// Relay sends the saved events to Kafka, oldest first, and deletes them once Kafka has
// them. When it stops between the two, it sends the last batch again.
type Relay struct {
	db        *postgres.DB
	publisher Publisher
	l         *zap.Logger
}

// NewRelay returns a Relay for the events that Store saved in db.
func NewRelay(db *postgres.DB, publisher Publisher, l *zap.Logger) *Relay {
	return &Relay{db: db, publisher: publisher, l: l}
}

// Run sends events until ctx is cancelled. Every instance of a service runs it, and one
// of them at a time does the work.
func (r *Relay) Run(ctx context.Context) {
	defer observability.ObserveOutbox(r.backlog)()

	for {
		sent, err := r.sendBatch(ctx)

		pause := pollInterval

		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			r.l.Error("outbox: failed to send events, trying again", zap.Duration("retry_in", failurePause), zap.Error(err))

			pause = failurePause
		case sent == batchSize: // there may be more
			continue
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(pause):
		}
	}
}

// backlog returns how many events wait, and how long the oldest one has.
func (r *Relay) backlog(ctx context.Context) (int64, time.Duration, error) {
	var (
		events int64
		oldest *time.Time
	)

	if err := r.db.QueryRow(ctx, backlogQuery).Scan(&events, &oldest); err != nil {
		return 0, 0, fmt.Errorf("count the events: %w", err)
	}

	if oldest == nil {
		return 0, 0, nil
	}

	return events, max(time.Since(*oldest), 0), nil
}

// sendBatch sends the oldest events and returns how many. It is 0 while another
// instance is sending.
func (r *Relay) sendBatch(ctx context.Context) (int, error) {
	sent := 0

	err := r.db.InTx(ctx, postgres.ReadCommitted, func(tx pgx.Tx) error {
		var locked bool
		if err := tx.QueryRow(ctx, lockQuery).Scan(&locked); err != nil {
			return fmt.Errorf("take the lock: %w", err)
		}

		if !locked {
			return nil
		}

		ids, msgs, err := readBatch(ctx, tx)
		if err != nil || len(ids) == 0 {
			return err
		}

		sendCtx, cancel := context.WithTimeout(ctx, sendTimeout)
		defer cancel()

		if err := r.publisher.Publish(sendCtx, msgs...); err != nil {
			return fmt.Errorf("send %d events: %w", len(msgs), err)
		}

		if _, err := tx.Exec(ctx, deleteQuery, ids); err != nil {
			return fmt.Errorf("delete the sent events: %w", err)
		}

		sent = len(ids)

		return nil
	})
	if err != nil {
		return 0, err
	}

	return sent, nil
}

func readBatch(ctx context.Context, tx pgx.Tx) ([]int64, []kafka.Message, error) {
	rows, err := tx.Query(ctx, selectQuery, batchSize)
	if err != nil {
		return nil, nil, fmt.Errorf("read the events: %w", err)
	}
	defer rows.Close()

	ids := make([]int64, 0, batchSize)
	msgs := make([]kafka.Message, 0, batchSize)

	for rows.Next() {
		var (
			id          int64
			msg         kafka.Message
			requestID   *uuid.UUID
			traceParent *string
		)

		if err := rows.Scan(
			&id, &msg.ID, &msg.Topic, &msg.Key, &requestID, &msg.Value, &msg.OccurredAt, &traceParent,
		); err != nil {
			return nil, nil, fmt.Errorf("read an event: %w", err)
		}

		if traceParent != nil {
			msg.TraceParent = *traceParent
		}

		if requestID != nil {
			msg.RequestID = *requestID
		}

		ids = append(ids, id)
		msgs = append(msgs, msg)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("read the events: %w", err)
	}

	return ids, msgs, nil
}
