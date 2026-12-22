// Package kafka sends and receives the events services tell each other about. The
// events are the messages in services/protos (parkly/<service>/v1/events.proto),
// and each names its own topic.
//
// Services don't send events directly: they save them with shared/outbox in the
// transaction of the change, and its relay sends them with a Producer. A Consumer
// gets them at least once, and in order for each key.
package kafka

import "time"

// Config is how a service reaches Kafka.
type Config struct {
	// Brokers are the host:port addresses to find the cluster at.
	Brokers []string `yaml:"brokers" validate:"required,min=1,dive,hostname_port" env:"KAFKA_BROKERS"`
	// RetryMinBackoff and RetryMaxBackoff bound how long a consumer waits after an event
	// failed. The wait doubles until an event succeeds.
	RetryMinBackoff time.Duration `yaml:"retry_min_backoff" validate:"gt=0" env:"KAFKA_RETRY_MIN_BACKOFF" env-default:"1s"`
	RetryMaxBackoff time.Duration `yaml:"retry_max_backoff" validate:"gt=0" env:"KAFKA_RETRY_MAX_BACKOFF" env-default:"30s"`
}
