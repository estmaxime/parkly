package kafka

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/logger"
	"github.com/estmaxime/parkly/services/shared/observability"
)

const (
	// handleTimeout bounds one try of an event. It fits into the services' 20-second
	// shutdown and into the time a rebalance waits for a consumer (60 seconds).
	handleTimeout = 15 * time.Second
	// brokerTimeout bounds a commit, and storing a dead letter.
	brokerTimeout = 5 * time.Second
)

// The headers added to a dead letter, next to the event's own.
const (
	headerDeadLetterError     = "dlq-error"
	headerDeadLetterPartition = "dlq-partition"
	headerDeadLetterOffset    = "dlq-offset"
)

var (
	errTopicTwice = errors.New("two subscriptions to one topic")
	errPanic      = errors.New("panic")
)

// Consumer reads topics as a member of a consumer group and hands their events to
// the handlers of its subscriptions.
//
// It handles one event at a time and commits it once it is handled. So an event is
// never lost, and events of one key stay in order. To handle more events at once,
// run more instances of the service, up to one per partition.
type Consumer struct {
	client     *kgo.Client
	group      string
	handlers   map[string]func(ctx context.Context, msg Message) error
	minBackoff time.Duration
	maxBackoff time.Duration
	telemetry  *observability.MessageConsumer
	l          *zap.Logger

	// lag is how many events of each partition this instance has read aren't handled yet.
	mu  sync.Mutex
	lag map[partitionID]int64
}

type partitionID struct {
	topic  string
	number int32
}

// NewConsumer returns a Consumer for the consumer group, which is the service's
// name: the service's instances share the partitions between them. A group that is
// new starts with the oldest events Kafka still has.
//
// It doesn't connect yet, so a service starts whether or not Kafka is up.
func NewConsumer(cfg Config, group string, l *zap.Logger, subscriptions ...Subscription) (*Consumer, error) {
	c := &Consumer{
		client:     nil,
		group:      group,
		handlers:   make(map[string]func(ctx context.Context, msg Message) error, len(subscriptions)),
		minBackoff: cfg.RetryMinBackoff,
		maxBackoff: max(cfg.RetryMinBackoff, cfg.RetryMaxBackoff),
		telemetry:  observability.NewMessageConsumer(group),
		l:          l,
		mu:         sync.Mutex{},
		lag:        make(map[partitionID]int64),
	}

	topics := make([]string, 0, len(subscriptions))

	for _, subscription := range subscriptions {
		topic, err := topicOf(subscription.desc)
		if err != nil {
			return nil, err
		}

		if _, ok := c.handlers[topic]; ok {
			return nil, fmt.Errorf("%s: %w", topic, errTopicTwice)
		}

		c.handlers[topic] = subscription.handle
		topics = append(topics, topic)
	}

	client, err := kgo.NewClient(
		kgo.SeedBrokers(cfg.Brokers...),
		kgo.ClientID(group),
		kgo.WithLogger(clientLogger{l: l}),
		kgo.ConsumerGroup(group),
		kgo.ConsumeTopics(topics...),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
		kgo.DisableAutoCommit(),
		// A partition only moves to another instance between two events, so the two
		// never handle the same event at once.
		kgo.BlockRebalanceOnPoll(),
		kgo.OnPartitionsRevoked(c.forgetLag),
	)
	if err != nil {
		return nil, fmt.Errorf("create kafka client: %w", err)
	}

	c.client = client

	return c, nil
}

// Run handles events until ctx is cancelled. Then it finishes the event that is
// being handled, leaves the group and closes the connections; it can't run again.
func (c *Consumer) Run(ctx context.Context) {
	c.l.Info("kafka consumer started", zap.String("group", c.group))

	stopObserving := c.telemetry.ObserveLag(c.observeLag)
	defer stopObserving()

	backoff := c.minBackoff

	for {
		// The client fetches many events ahead. Taking one at a time from it means that a
		// rebalance, which waits for AllowRebalance, never waits for more than one event.
		fetches := c.client.PollRecords(ctx, 1)
		if ctx.Err() != nil || fetches.IsClientClosed() {
			break
		}

		// Cancelling ctx stops the polling; the event that is being handled is finished.
		handled := c.process(context.WithoutCancel(ctx), fetches, backoff)

		c.client.AllowRebalance()

		if handled {
			backoff = c.minBackoff

			continue
		}

		wait(ctx, backoff)
		backoff = min(backoff*2, c.maxBackoff)
	}

	c.client.CloseAllowingRebalance()
	c.l.Info("kafka consumer stopped", zap.String("group", c.group))
}

// process handles the event in fetches and commits it. It returns false when that failed: then
// the event is fetched again, by this instance or by the one that has its partition by then.
// retryIn is only for the log.
func (c *Consumer) process(ctx context.Context, fetches kgo.Fetches, retryIn time.Duration) bool {
	fetches.EachError(func(topic string, partition int32, err error) {
		c.l.Warn("kafka consumer: failed to fetch",
			zap.String("topic", topic), zap.Int32("partition", partition), zap.Error(err))
	})

	handled := true

	fetches.EachPartition(func(fetched kgo.FetchTopicPartition) {
		for _, record := range fetched.Records {
			if err := c.try(ctx, record); err != nil {
				c.log(ctx, record).Error("kafka consumer: failed to handle an event, trying it again",
					zap.Duration("retry_in", retryIn), zap.Error(err))
				c.goBackTo(record)
				c.setLag(record, fetched.HighWatermark-record.Offset)

				handled = false

				return
			}

			c.commit(ctx, record)
			c.setLag(record, fetched.HighWatermark-record.Offset-1)
		}
	})

	return handled
}

// goBackTo makes record the next event of its partition again.
func (c *Consumer) goBackTo(record *kgo.Record) {
	c.client.SetOffsets(map[string]map[int32]kgo.EpochOffset{
		record.Topic: {record.Partition: {Epoch: record.LeaderEpoch, Offset: record.Offset}},
	})
}

// wait returns after d, or as soon as ctx is cancelled.
func wait(ctx context.Context, d time.Duration) {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}

// setLag records how many events of record's partition aren't handled yet.
func (c *Consumer) setLag(record *kgo.Record, events int64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.lag[partitionID{topic: record.Topic, number: record.Partition}] = max(events, 0)
}

// forgetLag forgets the partitions this instance no longer has: another one reports them now.
func (c *Consumer) forgetLag(_ context.Context, _ *kgo.Client, revoked map[string][]int32) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for topic, numbers := range revoked {
		for _, number := range numbers {
			delete(c.lag, partitionID{topic: topic, number: number})
		}
	}
}

// observeLag calls observe for every partition this instance has read events of.
func (c *Consumer) observeLag(observe func(topic string, partition int32, events int64)) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for id, events := range c.lag {
		observe(id.topic, id.number, events)
	}
}

// try hands an event to its handler once. An event the handler can never handle
// goes to the dead-letter topic, which counts as handled.
func (c *Consumer) try(ctx context.Context, record *kgo.Record) error {
	err := c.handle(ctx, record)
	if !IsPermanent(err) {
		return err
	}

	c.log(ctx, record).Error("kafka consumer: an event can't be handled, putting it on the dead-letter topic", zap.Error(err))

	ctx, cancel := context.WithTimeout(ctx, brokerTimeout)
	defer cancel()

	if err = c.client.ProduceSync(ctx, c.deadLetter(record, err)).FirstErr(); err != nil {
		return fmt.Errorf("store the dead letter: %w", err)
	}

	c.telemetry.DeadLettered(ctx, record.Topic)

	return nil
}

func (c *Consumer) handle(ctx context.Context, record *kgo.Record) (err error) {
	headers := headerCarrier{record: record}

	ctx, end := c.telemetry.Start(ctx, observability.ReceivedMessage{
		ID: headers.Get(headerEventID), Topic: record.Topic, Partition: record.Partition, Offset: record.Offset, Headers: headers,
	})

	defer func() { end(err) }()

	msg, err := toMessage(record)
	if err != nil {
		return Permanent(err)
	}

	ctx, cancel := context.WithTimeout(c.eventContext(ctx, record, msg.Meta), handleTimeout)
	defer cancel()

	defer func() {
		if recovered := recover(); recovered != nil {
			c.log(ctx, record).Error("kafka consumer: a handler panicked",
				zap.Any("panic", recovered), zap.ByteString("stack", debug.Stack()))

			err = Permanent(errPanic)
		}
	}()

	if err := c.handlers[record.Topic](ctx, msg); err != nil {
		return err
	}

	c.telemetry.Handled(ctx, record.Topic, msg.OccurredAt)

	return nil
}

// eventContext puts a logger and the ID of the request that caused the event in
// ctx, so one ID follows a request through every service.
func (c *Consumer) eventContext(ctx context.Context, record *kgo.Record, meta Meta) context.Context {
	ctx = logger.WithCtx(ctx, c.l.With(append(recordFields(record), zap.Stringer("event_id", meta.ID))...))

	if meta.RequestID == uuid.Nil {
		return ctx
	}

	return logger.WithRequestID(ctx, meta.RequestID)
}

// commit records that an event is handled. When that fails, the event may be
// handled again after a restart, unless a later one is committed.
func (c *Consumer) commit(ctx context.Context, record *kgo.Record) {
	ctx, cancel := context.WithTimeout(ctx, brokerTimeout)
	defer cancel()

	if err := c.client.CommitRecords(ctx, record); err != nil {
		c.log(ctx, record).Warn("kafka consumer: failed to commit", zap.Error(err))
	}
}

// deadLetter returns record for the dead-letter topic, with why it is there and
// where it was.
func (c *Consumer) deadLetter(record *kgo.Record, reason error) *kgo.Record {
	headers := append([]kgo.RecordHeader{}, record.Headers...)
	headers = append(headers,
		kgo.RecordHeader{Key: headerDeadLetterError, Value: []byte(reason.Error())},
		kgo.RecordHeader{Key: headerDeadLetterPartition, Value: []byte(strconv.Itoa(int(record.Partition)))},
		kgo.RecordHeader{Key: headerDeadLetterOffset, Value: []byte(strconv.FormatInt(record.Offset, 10))},
	)

	return &kgo.Record{ //nolint:exhaustruct // the client fills in the rest
		Topic:   DeadLetterTopic(record.Topic, c.group),
		Key:     record.Key,
		Value:   record.Value,
		Headers: headers,
	}
}

// log returns the logger for a line about record outside its handler, tagged with the trace
// the event is part of.
func (c *Consumer) log(ctx context.Context, record *kgo.Record) *zap.Logger {
	ctx = observability.ExtractTrace(ctx, headerCarrier{record: record})

	return c.l.With(append(recordFields(record), logger.TraceFields(ctx)...)...)
}

// recordFields says which event a log line is about. The content is never logged.
func recordFields(record *kgo.Record) []zap.Field {
	return []zap.Field{
		zap.String("topic", record.Topic),
		zap.Int32("partition", record.Partition),
		zap.Int64("offset", record.Offset),
	}
}
