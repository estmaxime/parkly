package kafka

import (
	"context"
	"sync"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

// maxQueued is how many events of a partition may wait in memory. Beyond that the
// partition is paused until they are handled, so a partition that keeps failing
// doesn't fill the memory.
const maxQueued = 1000

type partitionID struct {
	topic  string
	number int32
}

// partition is the queue between the poll loop, which never waits, and the
// goroutine that handles the partition's events.
type partition struct {
	client *kgo.Client
	id     partitionID
	cancel context.CancelFunc

	mu     sync.Mutex
	queue  []*kgo.Record
	paused bool
	// position is the offset after the last event that was handled, and end the one after the
	// last event Kafka has, as of the last fetch.
	position int64
	end      int64

	// wake has a token when there may be something to take from the queue.
	wake chan struct{}
	// quit is closed to stop the goroutine, which closes done when it has.
	quit chan struct{}
	done chan struct{}
}

// newPartition returns a partition whose next event is at offset position.
func newPartition(client *kgo.Client, id partitionID, position int64, cancel context.CancelFunc) *partition {
	return &partition{
		client:   client,
		id:       id,
		cancel:   cancel,
		mu:       sync.Mutex{},
		queue:    nil,
		paused:   false,
		position: position,
		end:      position,
		wake:     make(chan struct{}, 1),
		quit:     make(chan struct{}),
		done:     make(chan struct{}),
	}
}

// push adds events to the queue. end is the offset after the last event Kafka has.
func (p *partition) push(records []*kgo.Record, end int64) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.end = end
	p.queue = append(p.queue, records...)

	if !p.paused && len(p.queue) > maxQueued {
		p.paused = true
		p.client.PauseFetchPartitions(p.asMap())
	}

	select {
	case p.wake <- struct{}{}:
	default:
	}
}

// next waits for an event and takes it from the queue. It returns false once the
// partition is stopped, whatever is still queued: that is fetched again by the
// instance that gets the partition next.
func (p *partition) next() (*kgo.Record, bool) {
	for {
		select {
		case <-p.quit:
			return nil, false
		default:
		}

		if record := p.take(); record != nil {
			return record, true
		}

		select {
		case <-p.quit:
			return nil, false
		case <-p.wake:
		}
	}
}

func (p *partition) take() *kgo.Record {
	p.mu.Lock()
	defer p.mu.Unlock()

	if len(p.queue) == 0 {
		return nil
	}

	record := p.queue[0]
	p.queue[0] = nil
	p.queue = p.queue[1:]

	if len(p.queue) == 0 {
		p.queue = nil
		p.resume()
	}

	return record
}

// handled records that the event at offset is done.
func (p *partition) handled(offset int64) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.position = offset + 1
}

// lag returns how many events aren't handled yet.
func (p *partition) lag() int64 {
	p.mu.Lock()
	defer p.mu.Unlock()

	return max(p.end-p.position, 0)
}

// wait returns true after d, or false as soon as the partition is stopped.
func (p *partition) wait(d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-p.quit:
		return false
	case <-timer.C:
		return true
	}
}

// stop tells the goroutine to stop, at once if now is true and after the event it
// is handling otherwise.
func (p *partition) stop(now bool) {
	close(p.quit)

	if now {
		p.cancel()
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	// A pause outlives a rebalance, and the partition may come back.
	p.resume()
}

// resume fetches the partition again if it is paused. The caller holds mu.
func (p *partition) resume() {
	if p.paused {
		p.paused = false
		p.client.ResumeFetchPartitions(p.asMap())
	}
}

func (p *partition) asMap() map[string][]int32 {
	return map[string][]int32{p.id.topic: {p.id.number}}
}
