package observability

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// outboxTimeout bounds the query behind the outbox's metrics, which runs while Prometheus waits.
const outboxTimeout = 2 * time.Second

// Outcomes of a cache lookup.
const (
	CacheHit   CacheResult = "hit"
	CacheMiss  CacheResult = "miss"
	CacheError CacheResult = "error"
)

// CacheResult is how a cache lookup ended.
type CacheResult string

// CacheLookups counts the lookups in a service's cache.
type CacheLookups struct {
	lookups Counter
}

// NewCacheLookups returns a CacheLookups.
func NewCacheLookups() CacheLookups {
	return CacheLookups{lookups: NewCounter("parkly.cache.lookups", "Number of cache lookups, by how they ended.")}
}

// Add counts a lookup of key. Keys look like "booking:<id>", and what is before the first
// colon names the cache.
func (c CacheLookups) Add(ctx context.Context, key string, result CacheResult) {
	name, _, ok := strings.Cut(key, ":")
	if !ok {
		name = "other" // the whole key may be an id
	}

	c.lookups.Add(ctx, attribute.String("cache", name), attribute.String("result", string(result)))
}

// ObserveOutbox reports how many events wait in a service's outbox, and how old the oldest
// is. read runs whenever metrics are read, until the returned function is called.
//
// Every instance of a service reports the same table, so take the maximum, not the sum.
func ObserveOutbox(read func(ctx context.Context) (events int64, oldest time.Duration, err error)) func() {
	meter := otel.Meter(scope)

	pending := must(meter.Int64ObservableGauge("parkly.outbox.pending",
		metric.WithUnit("{event}"), metric.WithDescription("Number of saved events that aren't sent yet.")))
	age := must(meter.Float64ObservableGauge("parkly.outbox.oldest.age",
		metric.WithUnit("s"), metric.WithDescription("Age of the oldest event that isn't sent yet.")))

	registration := must(meter.RegisterCallback(func(ctx context.Context, o metric.Observer) error {
		ctx, cancel := context.WithTimeout(ctx, outboxTimeout)
		defer cancel()

		events, oldest, err := read(ctx)
		if err != nil {
			return fmt.Errorf("read the outbox: %w", err)
		}

		o.ObserveInt64(pending, events)
		o.ObserveFloat64(age, oldest.Seconds())

		return nil
	}, pending, age))

	return unregister(registration)
}

// unregister returns a function that ends a callback's registration.
func unregister(registration metric.Registration) func() {
	return func() {
		if registration == nil {
			return
		}

		if err := registration.Unregister(); err != nil {
			otel.Handle(err)
		}
	}
}

// tablePattern finds the first table a statement names.
var tablePattern = regexp.MustCompile(`(?i)\b(?:from|into|update|join)\s+(?:only\s+)?"?([a-z_][a-z0-9_.]*)`)

// SQLSummary returns the short name of a statement, such as "SELECT bookings". It names the
// statement's span and metrics, so it has nothing in it that varies from call to call.
func SQLSummary(statement string) string {
	fields := strings.Fields(statement)
	if len(fields) == 0 {
		return "UNKNOWN"
	}

	operation := strings.ToUpper(strings.TrimRight(fields[0], ";"))

	table := tablePattern.FindStringSubmatch(statement)
	if table == nil {
		return operation
	}

	return operation + " " + strings.ToLower(table[1])
}
