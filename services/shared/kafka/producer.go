package kafka

import (
	"context"
	"fmt"

	"github.com/twmb/franz-go/pkg/kgo"
	"go.uber.org/zap"
)

// Producer sends events. Services give it to outbox.Relay rather than use it themselves.
type Producer struct {
	client *kgo.Client
}

// NewProducer returns a Producer for the service clientID. It doesn't connect yet,
// so a service starts whether or not Kafka is up. The caller closes it.
//
// Every message is acknowledged by all in-sync replicas, and the client's own
// retries neither repeat nor reorder messages: both are the client's defaults.
func NewProducer(cfg Config, clientID string, l *zap.Logger) (*Producer, error) {
	client, err := kgo.NewClient(
		kgo.SeedBrokers(cfg.Brokers...),
		kgo.ClientID(clientID),
		kgo.WithLogger(clientLogger{l: l}),
	)
	if err != nil {
		return nil, fmt.Errorf("create kafka client: %w", err)
	}

	return &Producer{client: client}, nil
}

// Publish sends msgs in order and waits until Kafka has stored all of them. When it
// fails, some may have been stored: sending all of them again keeps the order, and
// repeats a few.
func (p *Producer) Publish(ctx context.Context, msgs ...Message) error {
	records := make([]*kgo.Record, 0, len(msgs))
	for _, msg := range msgs {
		records = append(records, toRecord(msg))
	}

	if err := p.client.ProduceSync(ctx, records...).FirstErr(); err != nil {
		return fmt.Errorf("produce: %w", err)
	}

	return nil
}

// Close closes the connections. A Publish that is still running fails.
func (p *Producer) Close() {
	p.client.Close()
}
