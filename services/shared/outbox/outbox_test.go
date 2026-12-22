package outbox_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v3"
	"go.uber.org/zap/zaptest"
	"google.golang.org/protobuf/proto"

	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"

	"github.com/estmaxime/parkly/services/shared/kafka"
	"github.com/estmaxime/parkly/services/shared/logger"
	"github.com/estmaxime/parkly/services/shared/observability"
	"github.com/estmaxime/parkly/services/shared/outbox"
	"github.com/estmaxime/parkly/services/shared/storage/postgres"
)

const (
	insert = `insert into outbox`

	testTraceParent = "00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-01"
)

var errKafkaDown = errors.New("kafka is down")

func newDB(t *testing.T) (*postgres.DB, pgxmock.PgxPoolIface) {
	t.Helper()

	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("new mock pool: %v", err)
	}

	t.Cleanup(mock.Close)

	return &postgres.DB{Pool: mock}, mock
}

func TestStore_Add(t *testing.T) {
	t.Parallel()

	db, mock := newDB(t)
	requestID, traceParent := uuid.New(), testTraceParent
	event := &userv1.UserEvent{Event: &userv1.UserEvent_UserDeleted{UserDeleted: &userv1.UserDeleted{UserId: "u1"}}}

	payload, err := proto.Marshal(event)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}

	mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	mock.ExpectExec(insert).
		WithArgs(pgxmock.AnyArg(), "parkly.users", "u1", &requestID, payload, &traceParent).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	mock.ExpectCommit()

	ctx := observability.WithTraceParent(logger.WithRequestID(t.Context(), requestID), traceParent)
	store := outbox.NewStore(db)

	if err := db.WithinTx(ctx, func(ctx context.Context) error { return store.Add(ctx, "u1", event) }); err != nil {
		t.Errorf("Add() = %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestStore_Add_Fails(t *testing.T) {
	t.Parallel()

	db, mock := newDB(t)
	store := outbox.NewStore(db)

	if err := store.Add(t.Context(), "u1", &userv1.UserEvent{}); err == nil {
		t.Error("Add saved an event without a transaction")
	}

	mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	mock.ExpectRollback()

	err := db.WithinTx(t.Context(), func(ctx context.Context) error {
		return store.Add(ctx, "u1", &userv1.UserDeleted{})
	})
	if err == nil {
		t.Error("Add saved a message that has no topic")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// fakePublisher records the batches it gets.
type fakePublisher struct {
	mu      sync.Mutex
	batches [][]kafka.Message
	errs    []error // the result of each call; nil after the last one
}

func (p *fakePublisher) Publish(_ context.Context, msgs ...kafka.Message) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	call := len(p.batches)
	p.batches = append(p.batches, msgs)

	if call < len(p.errs) {
		return p.errs[call]
	}

	return nil
}

type row struct {
	id  int64
	msg kafka.Message
}

func newRow(id int64, key string) row {
	return row{id: id, msg: kafka.Message{
		Meta: kafka.Meta{
			ID: uuid.New(), Topic: "parkly.users", Key: key,
			OccurredAt: time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC), RequestID: uuid.New(),
		},
		Value:       []byte{byte(id)},
		TraceParent: testTraceParent,
	}}
}

func expectLock(mock pgxmock.PgxPoolIface, locked bool) {
	mock.ExpectBeginTx(pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	mock.ExpectQuery(`pg_try_advisory_xact_lock\(2, 0\)`).
		WillReturnRows(pgxmock.NewRows([]string{"locked"}).AddRow(locked))
}

func expectRows(mock pgxmock.PgxPoolIface, rows ...row) {
	result := pgxmock.NewRows([]string{"id", "event_id", "topic", "key", "request_id", "payload", "created_at", "traceparent"})
	for _, r := range rows {
		result.AddRow(r.id, r.msg.ID, r.msg.Topic, r.msg.Key, &r.msg.RequestID, r.msg.Value, r.msg.OccurredAt, &r.msg.TraceParent)
	}

	mock.ExpectQuery(`from outbox\s+order by id\s+limit`).WithArgs(100).WillReturnRows(result)
}

// run runs the relay for a minute of fake time and checks that the mock saw everything it expects.
func run(t *testing.T, db *postgres.DB, mock pgxmock.PgxPoolIface, publisher outbox.Publisher) {
	t.Helper()

	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()

		outbox.NewRelay(db, publisher, zaptest.NewLogger(t)).Run(ctx)
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestRelay_SendsInOrderAndDeletes(t *testing.T) {
	t.Parallel()

	db, mock := newDB(t)
	rows := []row{newRow(3, "a"), newRow(5, "b"), newRow(6, "a")}

	expectLock(mock, true)
	expectRows(mock, rows...)
	mock.ExpectExec(`delete from outbox where id = any`).
		WithArgs([]int64{3, 5, 6}).WillReturnResult(pgxmock.NewResult("DELETE", 3))
	mock.ExpectCommit()

	publisher := &fakePublisher{}
	run(t, db, mock, publisher)

	if len(publisher.batches) != 1 || len(publisher.batches[0]) != len(rows) {
		t.Fatalf("sent %v, want one batch of %d", publisher.batches, len(rows))
	}

	for i, r := range rows {
		got := publisher.batches[0][i]
		if got.Meta != r.msg.Meta || string(got.Value) != string(r.msg.Value) || got.TraceParent != r.msg.TraceParent {
			t.Errorf("message %d = %+v, want %+v", i, got, r.msg)
		}
	}
}

// Nothing is deleted when sending fails, and the same events are sent again.
func TestRelay_KeepsWhatItCouldNotSend(t *testing.T) {
	t.Parallel()

	db, mock := newDB(t)
	saved := newRow(1, "a")

	expectLock(mock, true)
	expectRows(mock, saved)
	mock.ExpectRollback()

	expectLock(mock, true)
	expectRows(mock, saved)
	mock.ExpectExec(`delete from outbox`).WithArgs([]int64{1}).WillReturnResult(pgxmock.NewResult("DELETE", 1))
	mock.ExpectCommit()

	publisher := &fakePublisher{errs: []error{errKafkaDown}}
	run(t, db, mock, publisher)

	if len(publisher.batches) != 2 || publisher.batches[0][0].ID != publisher.batches[1][0].ID {
		t.Errorf("sent %v, want the same event twice", publisher.batches)
	}
}

func TestRelay_LeavesItToAnotherInstance(t *testing.T) {
	t.Parallel()

	db, mock := newDB(t)

	expectLock(mock, false)
	mock.ExpectCommit()

	publisher := &fakePublisher{}
	run(t, db, mock, publisher)

	if len(publisher.batches) != 0 {
		t.Errorf("sent %v without the lock", publisher.batches)
	}
}
