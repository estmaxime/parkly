package service

import (
	"context"
	"time"

	"go.uber.org/zap"
)

const (
	// processedEventsKept is longer than Kafka keeps any topic with pushes (7 days), so an event that
	// can still be delivered again is always remembered.
	processedEventsKept    = 8 * 24 * time.Hour
	processedEventsCleanup = 24 * time.Hour
)

// ProcessedEventsJob forgets the events that Kafka can't deliver again.
type ProcessedEventsJob struct {
	events ProcessedEventRepository
	l      *zap.Logger
}

// NewProcessedEventsJob returns a ProcessedEventsJob.
func NewProcessedEventsJob(events ProcessedEventRepository, l *zap.Logger) *ProcessedEventsJob {
	return &ProcessedEventsJob{events: events, l: l}
}

// Run cleans up now and then once a day, until ctx is done.
func (j *ProcessedEventsJob) Run(ctx context.Context) {
	ticker := time.NewTicker(processedEventsCleanup)
	defer ticker.Stop()

	for {
		deleted, err := j.events.DeleteBefore(ctx, time.Now().Add(-processedEventsKept))
		if err != nil {
			j.l.Warn("failed to forget old processed events", zap.Error(err))
		} else if deleted > 0 {
			j.l.Info("forgot old processed events", zap.Int64("count", deleted))
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
