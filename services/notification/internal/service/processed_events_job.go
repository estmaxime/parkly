package service

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/logger"
	"github.com/estmaxime/parkly/services/shared/observability"
)

const (
	// processedEventsKept is longer than Kafka keeps any topic with pushes (7 days), so an event that
	// can still be delivered again is always remembered.
	processedEventsKept    = 8 * 24 * time.Hour
	processedEventsCleanup = 24 * time.Hour
)

// ProcessedEventsJob forgets the events that Kafka can't deliver again.
type ProcessedEventsJob struct {
	events    ProcessedEventRepository
	telemetry *observability.Operation
	l         *zap.Logger
}

// NewProcessedEventsJob returns a ProcessedEventsJob.
func NewProcessedEventsJob(events ProcessedEventRepository, l *zap.Logger) *ProcessedEventsJob {
	return &ProcessedEventsJob{events: events, telemetry: observability.NewJob(), l: l}
}

// Run cleans up now and then once a day, until ctx is done.
func (j *ProcessedEventsJob) Run(ctx context.Context) {
	ticker := time.NewTicker(processedEventsCleanup)
	defer ticker.Stop()

	for {
		j.clean(ctx)

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (j *ProcessedEventsJob) clean(ctx context.Context) {
	ctx, end := j.telemetry.Start(ctx, "processed events cleanup")
	l := j.l.With(logger.TraceFields(ctx)...)

	deleted, err := j.events.DeleteBefore(ctx, time.Now().Add(-processedEventsKept))
	if err != nil {
		l.Warn("failed to forget old processed events", zap.Error(err))
	} else if deleted > 0 {
		l.Info("forgot old processed events", zap.Int64("count", deleted))
	}

	end(err)
}
