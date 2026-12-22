package service

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/logger"
	"github.com/estmaxime/parkly/services/shared/observability"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
)

// refundGrace is how long a booking has been called off before RefundJob
// finishes it. A cancel or reject changes the status, then refunds, and puts the
// status back if the refund fails. The job must not refund a booking while that
// request may still make it stand again, so this is well above the longest time
// the request's Stripe calls can take (80 seconds a try, three tries a call).
const refundGrace = 15 * time.Minute

// UnfinishedCallOffReader finds the called-off bookings that something is left to do for.
type UnfinishedCallOffReader interface {
	// GetUnfinishedCallOffs returns the bookings cancelled or rejected at or before
	// calledOffBefore that still have a paid payment or an event to publish,
	// deleted ones included.
	GetUnfinishedCallOffs(ctx context.Context, calledOffBefore time.Time) ([]*aggregate.Booking, error)
}

// CallOffFinisher refunds a called-off booking if it is paid, and publishes that it
// is called off, each at most once however often it is asked.
type CallOffFinisher interface {
	FinishCallOff(ctx context.Context, booking *aggregate.Booking) error
}

// RefundJob finishes the called-off bookings that still have a paid payment or an
// event to publish, so no refund and no event is lost: after a confirm, a deleted
// account or a deleted listing, when the refund failed or the service stopped, and
// for a payment that succeeded only after the booking was called off. That last
// refund is published to nobody: the booking's event went out before.
//
// What is left is read from the bookings and payments themselves, so there is
// no queue to keep. Several instances may run the job at once: a refund has the
// same idempotency key each time, and only one of them publishes the event.
type RefundJob struct {
	reader        UnfinishedCallOffReader
	finisher      CallOffFinisher
	checkInterval time.Duration
	telemetry     *observability.Operation
	l             *zap.Logger
}

// NewRefundJob returns a job that checks every checkInterval.
func NewRefundJob(
	reader UnfinishedCallOffReader, finisher CallOffFinisher, checkInterval time.Duration, l *zap.Logger,
) *RefundJob {
	if l == nil {
		l = zap.NewNop()
	}

	return &RefundJob{
		reader: reader, finisher: finisher, checkInterval: checkInterval, telemetry: observability.NewJob(), l: l,
	}
}

// Run checks at once, then every checkInterval until ctx is cancelled.
func (j *RefundJob) Run(ctx context.Context) {
	j.l.Info("refund job started", zap.Duration("check_interval", j.checkInterval))

	j.tick(ctx)

	ticker := time.NewTicker(j.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			j.l.Info("refund job stopped")

			return
		case <-ticker.C:
			j.tick(ctx)
		}
	}
}

func (j *RefundJob) tick(ctx context.Context) {
	ctx, end := j.telemetry.Start(logger.WithCtx(ctx, j.l), "refund")
	end(j.check(ctx))
}

// check finishes the called-off bookings that something is left to do for. It logs what fails,
// and returns it for the job's metrics.
func (j *RefundJob) check(ctx context.Context) error {
	l := j.l.With(logger.TraceFields(ctx)...)

	bookings, err := j.reader.GetUnfinishedCallOffs(ctx, time.Now().Add(-refundGrace))
	if err != nil {
		l.Error("refund job: failed to list the unfinished called-off bookings", zap.Error(err))

		return err //nolint:wrapcheck // logged above
	}

	var failed error

	for _, booking := range bookings {
		if ctx.Err() != nil {
			break
		}

		if err = j.finisher.FinishCallOff(ctx, booking); err != nil {
			failed = err

			// Still unfinished: the next check tries again, and logs this again until it succeeds.
			l.Error("refund job: failed to finish a called-off booking",
				zap.Error(err), zap.String("booking_id", booking.ID.String()), zap.String("user_id", booking.UserID.String()))

			continue
		}

		l.Info("refund job: finished a called-off booking",
			zap.String("booking_id", booking.ID.String()), zap.String("user_id", booking.UserID.String()))
	}

	return failed
}
