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
	// maxPollRecords is how many events are taken from the client at once.
	maxPollRecords = 500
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
// Every partition has a goroutine of its own, which handles its events one after
// the other and commits each once it is handled. So an event is never lost, events
// of one key stay in order, and a partition whose event keeps failing doesn't hold
// up the others.
type Consumer struct {
	client     *kgo.Client
	group      string
	handlers   map[string]func(ctx context.Context, msg Message) error
	minBackoff time.Duration
	maxBackoff time.Duration
	telemetry  *observability.MessageConsumer
	l          *zap.Logger

	mu         sync.Mutex
	partitions map[partitionID]*partition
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
		partitions: make(map[partitionID]*partition),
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
		// Partitions are only taken away between polls, and only after their
		// goroutine has stopped: another instance never handles an event at the
		// same time as this one.
		kgo.BlockRebalanceOnPoll(),
		kgo.OnPartitionsRevoked(func(_ context.Context, _ *kgo.Client, revoked map[string][]int32) {
			c.stop(revoked, false)
		}),
		kgo.OnPartitionsLost(func(_ context.Context, _ *kgo.Client, lost map[string][]int32) {
			c.stop(lost, true)
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("create kafka client: %w", err)
	}

	c.client = client

	return c, nil
}

// Run handles events until ctx is cancelled. Then it finishes the events that are
// being handled, leaves the group and closes the connections; it can't run again.
func (c *Consumer) Run(ctx context.Context) {
	c.l.Info("kafka consumer started", zap.String("group", c.group))

	stopObserving := c.telemetry.ObserveLag(c.observeLag)
	defer stopObserving()

	for {
		fetches := c.client.PollRecords(ctx, maxPollRecords)
		if ctx.Err() != nil || fetches.IsClientClosed() {
			break
		}

		fetches.EachError(func(topic string, partition int32, err error) {
			c.l.Warn("kafka consumer: failed to fetch",
				zap.String("topic", topic), zap.Int32("partition", partition), zap.Error(err))
		})
		fetches.EachPartition(func(fetched kgo.FetchTopicPartition) {
			if len(fetched.Records) > 0 {
				id := partitionID{topic: fetched.Topic, number: fetched.Partition}
				c.partition(ctx, id, fetched.Records[0].Offset).push(fetched.Records, fetched.HighWatermark)
			}
		})

		c.client.AllowRebalance()
	}

	c.stopAll()
	c.client.CloseAllowingRebalance()
	c.l.Info("kafka consumer stopped", zap.String("group", c.group))
}

// partition returns the running partition id, and starts it on its first events, which begin
// at offset first.
func (c *Consumer) partition(ctx context.Context, id partitionID, first int64) *partition {
	c.mu.Lock()
	defer c.mu.Unlock()

	if p, ok := c.partitions[id]; ok {
		return p
	}

	// Cancelling ctx stops the polling; what is being handled then is finished.
	workCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	p := newPartition(c.client, id, first, cancel)
	c.partitions[id] = p

	go func() {
		defer close(p.done)
		defer cancel()

		c.work(workCtx, p)
	}()

	return p
}

// stop stops the given partitions and waits for them. The event being handled is
// finished first, unless the partition is lost: then it already belongs to another
// instance.
func (c *Consumer) stop(partitions map[string][]int32, lost bool) {
	stopped := make([]*partition, 0)

	c.mu.Lock()

	for topic, numbers := range partitions {
		for _, number := range numbers {
			id := partitionID{topic: topic, number: number}
			if p, ok := c.partitions[id]; ok {
				stopped = append(stopped, p)

				delete(c.partitions, id)
			}
		}
	}

	c.mu.Unlock()

	for _, p := range stopped {
		p.stop(lost)
	}

	for _, p := range stopped {
		<-p.done
	}
}

func (c *Consumer) stopAll() {
	all := make(map[string][]int32)

	c.mu.Lock()

	for id := range c.partitions {
		all[id.topic] = append(all[id.topic], id.number)
	}

	c.mu.Unlock()

	c.stop(all, false)
}

// work handles the events of a partition, in order, until it is stopped.
func (c *Consumer) work(ctx context.Context, p *partition) {
	for {
		record, ok := p.next()
		if !ok || !c.process(ctx, p, record) {
			return
		}

		c.commit(ctx, record)
		p.handled(record.Offset)
	}
}

// observeLag calls observe for every partition this instance has.
func (c *Consumer) observeLag(observe func(topic string, partition int32, events int64)) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for id, p := range c.partitions {
		observe(id.topic, id.number, p.lag())
	}
}

// process tries an event until it is handled or put aside as a dead letter. It
// returns false when the partition is stopped before that.
func (c *Consumer) process(ctx context.Context, p *partition, record *kgo.Record) bool {
	backoff := c.minBackoff

	for {
		err := c.try(ctx, record)
		if err == nil {
			return true
		}

		c.log(ctx, record).Error("kafka consumer: failed to handle an event, trying it again",
			zap.Duration("retry_in", backoff), zap.Error(err))

		if !p.wait(backoff) {
			return false
		}

		backoff = min(backoff*2, c.maxBackoff)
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
