package kafka_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/twmb/franz-go/pkg/kfake"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap/zaptest"
	"google.golang.org/protobuf/proto"

	bookingpaymentv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/booking_payment/v1"
	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"

	"github.com/estmaxime/parkly/services/shared/kafka"
	"github.com/estmaxime/parkly/services/shared/logger"
)

const (
	group       = "notification"
	lagGroup    = "lag-test"
	countsTopic = "parkly.booking-counts"
	usersTopic  = "parkly.users"
	partitions  = 3
	waitFor     = 20 * time.Second
)

var (
	errTemporary = errors.New("database is down")

	// metrics reads what every consumer of these tests measured.
	metrics = metric.NewManualReader()
)

func TestMain(m *testing.M) {
	otel.SetMeterProvider(metric.NewMeterProvider(metric.WithReader(metrics)))
	os.Exit(m.Run())
}

func newCluster(t *testing.T) kafka.Config {
	t.Helper()

	cluster, err := kfake.NewCluster(kfake.NumBrokers(1), kfake.SeedTopics(partitions,
		countsTopic, usersTopic, kafka.DeadLetterTopic(countsTopic, group)))
	if err != nil {
		t.Fatalf("start the fake cluster: %v", err)
	}

	t.Cleanup(cluster.Close)

	return kafka.Config{
		Brokers:         cluster.ListenAddrs(),
		RetryMinBackoff: 10 * time.Millisecond,
		RetryMaxBackoff: 50 * time.Millisecond,
	}
}

// count is the event the tests send: "the listing key has had total bookings".
func count(t *testing.T, key string, total int) kafka.Message {
	t.Helper()

	value, err := proto.Marshal(&bookingpaymentv1.BookingCountChanged{ParkingId: key, TotalBookings: int32(total)})
	if err != nil {
		t.Fatalf("encode: %v", err)
	}

	return kafka.Message{
		Meta: kafka.Meta{
			ID: uuid.New(), Topic: countsTopic, Key: key,
			OccurredAt: time.Now().UTC(), RequestID: uuid.New(),
		},
		Value: value,
	}
}

func publish(t *testing.T, cfg kafka.Config, msgs ...kafka.Message) {
	t.Helper()

	producer, err := kafka.NewProducer(cfg, "booking-payment", zaptest.NewLogger(t))
	if err != nil {
		t.Fatalf("NewProducer() = %v", err)
	}
	defer producer.Close()

	if err := producer.Publish(t.Context(), msgs...); err != nil {
		t.Fatalf("Publish() = %v", err)
	}
}

// handled collects what a handler got, per key.
type handled struct {
	mu     sync.Mutex
	totals map[string][]int
	total  int
}

func (h *handled) add(event *bookingpaymentv1.BookingCountChanged) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.totals == nil {
		h.totals = make(map[string][]int)
	}

	h.totals[event.GetParkingId()] = append(h.totals[event.GetParkingId()], int(event.GetTotalBookings()))
	h.total++
}

func (h *handled) count() int {
	h.mu.Lock()
	defer h.mu.Unlock()

	return h.total
}

func (h *handled) of(key string) []int {
	h.mu.Lock()
	defer h.mu.Unlock()

	return slices.Clone(h.totals[key])
}

type countHandler = func(ctx context.Context, meta kafka.Meta, event *bookingpaymentv1.BookingCountChanged) error

// start runs a consumer until the returned function is called, which waits for it to stop.
func start(t *testing.T, cfg kafka.Config, handle countHandler) func() {
	t.Helper()

	return startIn(t, cfg, group, handle)
}

func startIn(t *testing.T, cfg kafka.Config, group string, handle countHandler) func() {
	t.Helper()

	consumer, err := kafka.NewConsumer(cfg, group, zaptest.NewLogger(t), kafka.On(handle))
	if err != nil {
		t.Fatalf("NewConsumer() = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	go func() {
		defer close(done)

		consumer.Run(ctx)
	}()

	stop := sync.OnceFunc(func() {
		cancel()

		select {
		case <-done:
		case <-time.After(waitFor):
			t.Error("the consumer didn't stop")
		}
	})
	t.Cleanup(stop)

	return stop
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()

	deadline := time.Now().Add(waitFor)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}

		time.Sleep(5 * time.Millisecond)
	}
}

// partitionOf returns the partition of the events of key.
func partitionOf(key string) int {
	return kgo.StickyKeyPartitioner(nil).ForTopic(countsTopic).
		Partition(&kgo.Record{Key: []byte(key)}, partitions)
}

// lag returns how many events of each partition aren't handled yet, as the instances of lagGroup
// report it.
func lag(t *testing.T) map[string]int64 {
	t.Helper()

	var collected metricdata.ResourceMetrics
	if err := metrics.Collect(t.Context(), &collected); err != nil {
		t.Fatalf("collect metrics: %v", err)
	}

	events := make(map[string]int64)

	for _, scoped := range collected.ScopeMetrics {
		for _, m := range scoped.Metrics {
			gauge, ok := m.Data.(metricdata.Gauge[int64])
			if !ok || m.Name != "parkly.messaging.consumer.lag" {
				continue
			}

			for _, point := range gauge.DataPoints {
				if name, _ := point.Attributes.Value(attribute.Key("messaging.consumer.group.name")); name.AsString() == lagGroup {
					partition, _ := point.Attributes.Value(attribute.Key("messaging.destination.partition.id"))
					events[partition.AsString()] = point.Value
				}
			}
		}
	}

	return events
}

func upTo(n int) []int {
	numbers := make([]int, n)
	for i := range numbers {
		numbers[i] = i
	}

	return numbers
}

func TestTopicOf(t *testing.T) {
	t.Parallel()

	if topic, err := kafka.TopicOf(&userv1.UserEvent{}); err != nil || topic != usersTopic {
		t.Errorf("TopicOf(UserEvent) = %q, %v, want %q", topic, err, usersTopic)
	}

	if topic, err := kafka.TopicOf(&userv1.UserDeleted{}); err == nil {
		t.Errorf("TopicOf(UserDeleted) = %q, want an error: it is sent inside a UserEvent", topic)
	}
}

func TestConsumer_HandlesEventsInOrder(t *testing.T) {
	t.Parallel()

	cfg := newCluster(t)

	const perKey = 200

	keys := []string{"a", "b", "c", "d", "e", "f"}
	msgs := make([]kafka.Message, 0, perKey*len(keys))

	for i := range perKey {
		for _, key := range keys {
			msgs = append(msgs, count(t, key, i))
		}
	}

	publish(t, cfg, msgs...)

	var got handled

	start(t, cfg, func(_ context.Context, _ kafka.Meta, event *bookingpaymentv1.BookingCountChanged) error {
		got.add(event)

		return nil
	})

	eventually(t, "every event", func() bool { return got.count() >= len(msgs) })

	for _, key := range keys {
		if totals := got.of(key); !slices.Equal(totals, upTo(perKey)) {
			t.Errorf("events of %s = %v, want 0 to %d in order", key, totals, perKey-1)
		}
	}
}

func TestConsumer_PassesMeta(t *testing.T) {
	t.Parallel()

	cfg := newCluster(t)
	want := count(t, "a", 1)
	publish(t, cfg, want)

	type result struct {
		meta      kafka.Meta
		requestID uuid.UUID
	}

	got := make(chan result, 1)

	start(t, cfg, func(ctx context.Context, meta kafka.Meta, _ *bookingpaymentv1.BookingCountChanged) error {
		requestID, _ := logger.RequestIDFromCtx(ctx)
		got <- result{meta: meta, requestID: requestID}

		return nil
	})

	select {
	case res := <-got:
		if res.meta != want.Meta {
			t.Errorf("meta = %+v, want %+v", res.meta, want.Meta)
		}

		if res.requestID != want.RequestID {
			t.Errorf("request ID in the context = %v, want %v", res.requestID, want.RequestID)
		}
	case <-time.After(waitFor):
		t.Fatal("the event didn't arrive")
	}
}

// The trace a change was made in goes with its event, over Kafka, to the handler.
func TestConsumer_ContinuesTheTrace(t *testing.T) {
	t.Parallel()

	const traceID = "0af7651916cd43dd8448eb211c80319c"

	cfg := newCluster(t)
	msg := count(t, "a", 1)
	msg.TraceParent = "00-" + traceID + "-b7ad6b7169203331-01"
	publish(t, cfg, msg)

	got := make(chan string, 1)

	start(t, cfg, func(ctx context.Context, _ kafka.Meta, _ *bookingpaymentv1.BookingCountChanged) error {
		got <- trace.SpanContextFromContext(ctx).TraceID().String()

		return nil
	})

	select {
	case id := <-got:
		if id != traceID {
			t.Errorf("the handler is in trace %s, want %s", id, traceID)
		}
	case <-time.After(waitFor):
		t.Fatal("the event didn't arrive")
	}
}

// stuckHandler fails the first event of the key "stuck" until it is fixed.
type stuckHandler struct {
	got   handled
	tries atomic.Int32
	fixed atomic.Bool
}

func (h *stuckHandler) handle(_ context.Context, _ kafka.Meta, event *bookingpaymentv1.BookingCountChanged) error {
	if event.GetParkingId() == "stuck" && event.GetTotalBookings() == 0 && !h.fixed.Load() {
		h.tries.Add(1)

		return errTemporary
	}

	h.got.add(event)

	return nil
}

// A partition whose event keeps failing waits for it, and the others go on.
func TestConsumer_RetriesUntilHandled(t *testing.T) {
	t.Parallel()

	cfg := newCluster(t)

	const others = 20

	msgs := make([]kafka.Message, 0, others+2)
	msgs = append(msgs, count(t, "stuck", 0), count(t, "stuck", 1))
	free := 0

	for i := range others {
		key := "other-" + strconv.Itoa(i)
		msgs = append(msgs, count(t, key, 0))

		if partitionOf(key) != partitionOf("stuck") {
			free++
		}
	}

	publish(t, cfg, msgs...)

	var handler stuckHandler

	start(t, cfg, handler.handle)

	eventually(t, "some retries and every event of the other partitions", func() bool {
		return handler.tries.Load() >= 3 && handler.got.count() >= free
	})

	if got := handler.got.count(); got != free || free == 0 {
		t.Errorf("handled %d events while one fails, want the %d of the other partitions", got, free)
	}

	handler.fixed.Store(true)

	eventually(t, "every event", func() bool { return handler.got.count() >= len(msgs) })

	if totals := handler.got.of("stuck"); !slices.Equal(totals, upTo(2)) {
		t.Errorf("events of the stuck key = %v, want [0 1]", totals)
	}
}

// An event that keeps failing doesn't keep its partition from moving to another instance, which
// goes on with that event.
func TestConsumer_RebalancesWhileEventsFail(t *testing.T) {
	t.Parallel()

	cfg := newCluster(t)
	keys := []string{"a", "b", "c", "d", "e", "f"}
	msgs := make([]kafka.Message, 0, 2*len(keys))

	for i := range 2 {
		for _, key := range keys {
			msgs = append(msgs, count(t, key, i))
		}
	}

	publish(t, cfg, msgs...)

	var (
		tries atomic.Int32
		got   handled
	)

	stopFirst := start(t, cfg, func(context.Context, kafka.Meta, *bookingpaymentv1.BookingCountChanged) error {
		tries.Add(1)

		return errTemporary
	})

	eventually(t, "events to fail", func() bool { return tries.Load() >= 3 })
	start(t, cfg, func(_ context.Context, _ kafka.Meta, event *bookingpaymentv1.BookingCountChanged) error {
		got.add(event)

		return nil
	})
	eventually(t, "a partition to move while the first instance runs", func() bool { return got.count() > 0 })
	stopFirst()
	eventually(t, "every event", func() bool { return got.count() >= len(msgs) })

	for _, key := range keys {
		if totals := got.of(key); !slices.Equal(totals, upTo(2)) {
			t.Errorf("events of %s = %v, want [0 1]", key, totals)
		}
	}
}

func TestConsumer_ReportsItsLag(t *testing.T) {
	t.Parallel()

	cfg := newCluster(t)
	msgs := []kafka.Message{count(t, "stuck", 0), count(t, "stuck", 1), count(t, "stuck", 2)}
	keyOf := make(map[int]string, partitions)

	// One event for each of the other partitions.
	for i := 0; len(keyOf) < partitions-1; i++ {
		key := "other-" + strconv.Itoa(i)
		if number := partitionOf(key); number != partitionOf("stuck") && keyOf[number] == "" {
			keyOf[number] = key
			msgs = append(msgs, count(t, key, 0))
		}
	}

	publish(t, cfg, msgs...)

	var handler stuckHandler

	stopFirst := startIn(t, cfg, lagGroup, handler.handle)
	want := map[string]int64{"0": 0, "1": 0, "2": 0}
	want[strconv.Itoa(partitionOf("stuck"))] = 3

	eventually(t, "a lag of the 3 events that wait", func() bool { return maps.Equal(lag(t), want) })
	handler.fixed.Store(true)

	want[strconv.Itoa(partitionOf("stuck"))] = 0

	eventually(t, "no lag", func() bool { return maps.Equal(lag(t), want) })

	// The second instance reads no event, so it reports nothing; the first must forget what it gave away.
	stopSecond := startIn(t, cfg, lagGroup, handler.handle)

	eventually(t, "the first instance to forget a partition", func() bool { return len(lag(t)) < partitions })
	stopSecond()
	stopFirst()

	if got := lag(t); len(got) != 0 {
		t.Errorf("lag after both stopped = %v, want none", got)
	}
}

func TestConsumer_DeadLetters(t *testing.T) {
	t.Parallel()

	garbage := count(t, "a", 0)
	garbage.Value = []byte("\xff not protobuf")

	noID := count(t, "a", 0)
	noID.ID = uuid.Nil

	testCases := []struct {
		name string
		msg  kafka.Message
		err  error
	}{
		{name: "permanent error", msg: count(t, "a", 7), err: kafka.Permanent(errors.New("no such size"))},
		{name: "wrapped permanent error", msg: count(t, "a", 7), err: fmt.Errorf("index: %w", kafka.Permanent(errTemporary))},
		{name: "not an event", msg: garbage},
		{name: "no event id", msg: noID},
		{name: "panic", msg: count(t, "a", 8)},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg := newCluster(t)
			publish(t, cfg, tc.msg, count(t, "a", 1))

			var got handled

			start(t, cfg, func(_ context.Context, _ kafka.Meta, event *bookingpaymentv1.BookingCountChanged) error {
				switch event.GetTotalBookings() {
				case 7:
					return tc.err
				case 8:
					panic("boom")
				}

				got.add(event)

				return nil
			})

			letter := readOne(t, cfg, kafka.DeadLetterTopic(countsTopic, group))

			if string(letter.Value) != string(tc.msg.Value) || string(letter.Key) != tc.msg.Key {
				t.Errorf("dead letter = %q %q, want the event unchanged", letter.Key, letter.Value)
			}

			for _, name := range []string{"event-id", "dlq-error", "dlq-partition", "dlq-offset"} {
				if !slices.ContainsFunc(letter.Headers, func(h kgo.RecordHeader) bool {
					return h.Key == name && len(h.Value) > 0
				}) {
					t.Errorf("the dead letter has no %s header", name)
				}
			}

			eventually(t, "the event after it", func() bool { return got.count() == 1 })
		})
	}
}

func readOne(t *testing.T, cfg kafka.Config, topic string) *kgo.Record {
	t.Helper()

	client, err := kgo.NewClient(kgo.SeedBrokers(cfg.Brokers...), kgo.ConsumeTopics(topic))
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(t.Context(), waitFor)
	defer cancel()

	fetches := client.PollFetches(ctx)
	if err := fetches.Err(); err != nil {
		t.Fatalf("read %s: %v", topic, err)
	}

	return fetches.Records()[0]
}

// Stopping finishes the event being handled and commits it. The next run goes on after it.
func TestConsumer_StopsAfterTheCurrentEvent(t *testing.T) {
	t.Parallel()

	cfg := newCluster(t)
	publish(t, cfg, count(t, "a", 0), count(t, "a", 1), count(t, "a", 2))

	var (
		first   handled
		started = make(chan struct{})
		release = make(chan struct{})
	)

	stop := start(t, cfg, func(ctx context.Context, _ kafka.Meta, event *bookingpaymentv1.BookingCountChanged) error {
		if event.GetTotalBookings() == 1 {
			close(started)
			<-release

			if err := ctx.Err(); err != nil {
				return err
			}
		}

		first.add(event)

		return nil
	})

	<-started

	time.AfterFunc(50*time.Millisecond, func() { close(release) })
	stop()

	if totals := first.of("a"); !slices.Equal(totals, upTo(2)) {
		t.Fatalf("the first run handled %v, want [0 1]", totals)
	}

	var second handled

	start(t, cfg, func(_ context.Context, _ kafka.Meta, event *bookingpaymentv1.BookingCountChanged) error {
		second.add(event)

		return nil
	})

	eventually(t, "the last event", func() bool { return second.count() > 0 })

	if totals := second.of("a"); !slices.Equal(totals, []int{2}) {
		t.Errorf("the second run handled %v, want [2]", totals)
	}
}

// Instances join and leave while events are handled. None may be lost, and no two instances
// may handle events of one key at the same time.
func TestConsumer_Rebalances(t *testing.T) {
	t.Parallel()

	cfg := newCluster(t)

	const perKey = 60

	keys := []string{"a", "b", "c", "d", "e", "f"}
	msgs := make([]kafka.Message, 0, perKey*len(keys))

	for i := range perKey {
		for _, key := range keys {
			msgs = append(msgs, count(t, key, i))
		}
	}

	publish(t, cfg, msgs...)

	var (
		got    handled
		busy   sync.Map
		handle = func(_ context.Context, _ kafka.Meta, event *bookingpaymentv1.BookingCountChanged) error {
			if _, taken := busy.LoadOrStore(event.GetParkingId(), true); taken {
				t.Errorf("two instances handle events of %s at once", event.GetParkingId())
			}

			time.Sleep(2 * time.Millisecond)
			busy.Delete(event.GetParkingId())
			got.add(event)

			return nil
		}
	)

	stopFirst := start(t, cfg, handle)

	eventually(t, "the first instance to start", func() bool { return got.count() > 10 })
	start(t, cfg, handle)
	time.Sleep(100 * time.Millisecond)
	stopFirst()

	eventually(t, "every event", func() bool {
		return !slices.ContainsFunc(keys, func(key string) bool {
			totals := got.of(key)

			return len(totals) == 0 || totals[len(totals)-1] != perKey-1
		})
	})

	for _, key := range keys {
		if totals := got.of(key); !slices.Equal(totals, upTo(perKey)) {
			t.Errorf("events of %s = %v, want 0 to %d in order", key, totals, perKey-1)
		}
	}
}

func TestNewConsumer_RejectsBadSubscriptions(t *testing.T) {
	t.Parallel()

	cfg := kafka.Config{Brokers: []string{"localhost:9092"}, RetryMinBackoff: time.Second, RetryMaxBackoff: time.Second}
	users := kafka.On(func(context.Context, kafka.Meta, *userv1.UserEvent) error { return nil })
	noTopic := kafka.On(func(context.Context, kafka.Meta, *userv1.UserDeleted) error { return nil })

	if _, err := kafka.NewConsumer(cfg, group, zaptest.NewLogger(t), users, users); err == nil {
		t.Error("NewConsumer accepted two subscriptions to one topic")
	}

	if _, err := kafka.NewConsumer(cfg, group, zaptest.NewLogger(t), noTopic); err == nil ||
		!strings.Contains(err.Error(), "UserDeleted") {
		t.Errorf("NewConsumer() = %v, want an error naming UserDeleted, which has no topic", err)
	}
}

// While Kafka is down, Publish gives up when its context does.
func TestProducer_GivesUpWithoutKafka(t *testing.T) {
	t.Parallel()

	cfg := kafka.Config{Brokers: []string{"127.0.0.1:1"}, RetryMinBackoff: time.Second, RetryMaxBackoff: time.Second}

	producer, err := kafka.NewProducer(cfg, "user", zaptest.NewLogger(t))
	if err != nil {
		t.Fatalf("NewProducer() = %v", err)
	}
	defer producer.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()

	begin := time.Now()

	if err := producer.Publish(ctx, count(t, "a", 1)); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Publish() = %v, want %v", err, context.DeadlineExceeded)
	}

	if took := time.Since(begin); took > 5*time.Second {
		t.Errorf("Publish() took %v after its context ended", took)
	}
}

func TestPermanent(t *testing.T) {
	t.Parallel()

	if kafka.Permanent(nil) != nil {
		t.Error("Permanent(nil) isn't nil")
	}

	if err := kafka.Permanent(errTemporary); !kafka.IsPermanent(err) || !errors.Is(err, errTemporary) {
		t.Errorf("Permanent(err) = %v, want a permanent error that wraps err", err)
	}

	if kafka.IsPermanent(errTemporary) {
		t.Error("IsPermanent is true for an unmarked error")
	}
}

func TestPermanentIf(t *testing.T) {
	t.Parallel()

	refused, other := errors.New("refused"), errors.New("other")
	wrapped := fmt.Errorf("save: %w", refused)

	if err := kafka.PermanentIf(wrapped, other, refused); !kafka.IsPermanent(err) || !errors.Is(err, refused) {
		t.Errorf("PermanentIf(a target) = %v, want it permanent", err)
	}

	if err := kafka.PermanentIf(other, refused); kafka.IsPermanent(err) || !errors.Is(err, other) {
		t.Errorf("PermanentIf(not a target) = %v, want it unchanged", err)
	}

	if err := kafka.PermanentIf(nil, refused); err != nil {
		t.Errorf("PermanentIf(nil) = %v", err)
	}
}
