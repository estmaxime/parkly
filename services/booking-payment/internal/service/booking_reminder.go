package service

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/logger"
	"github.com/estmaxime/parkly/services/shared/observability"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
)

// EndedBookingRepository finds the bookings that are over and remembers which
// drivers were asked for a review.
type EndedBookingRepository interface {
	// GetReviewDue returns the active bookings that ended at or before cutoff and
	// whose driver wasn't asked yet.
	GetReviewDue(ctx context.Context, cutoff time.Time) ([]*aggregate.Booking, error)
	// MarkReviewReminded records that the driver is asked, and reports whether they still had to be.
	MarkReviewReminded(ctx context.Context, bookingID entity.BookingID) (bool, error)
}

// BookingReminderJob periodically publishes the bookings that have ended, once
// each. The notification service then asks the driver for a review.
type BookingReminderJob struct {
	tx            Transactor
	bookings      EndedBookingRepository
	events        EventPublisher
	checkInterval time.Duration
	telemetry     *observability.Operation
	l             *zap.Logger
}

// NewBookingReminderJob returns a job that checks every checkInterval.
func NewBookingReminderJob(
	tx Transactor, bookings EndedBookingRepository, events EventPublisher, checkInterval time.Duration, l *zap.Logger,
) *BookingReminderJob {
	if l == nil {
		l = zap.NewNop()
	}

	return &BookingReminderJob{
		tx: tx, bookings: bookings, events: events, checkInterval: checkInterval, telemetry: observability.NewJob(), l: l,
	}
}

// Run checks once at once, so bookings that are already over are published on
// startup, then every checkInterval until ctx is cancelled.
func (j *BookingReminderJob) Run(ctx context.Context) {
	j.l.Info("booking review reminder job started", zap.Duration("check_interval", j.checkInterval))

	j.tick(ctx)

	ticker := time.NewTicker(j.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			j.l.Info("booking review reminder job stopped")

			return
		case <-ticker.C:
			j.tick(ctx)
		}
	}
}

func (j *BookingReminderJob) tick(ctx context.Context) {
	ctx, end := j.telemetry.Start(logger.WithCtx(ctx, j.l), "booking reminder")
	end(j.check(ctx))
}

// check publishes the bookings that have ended. It logs what fails, and returns it for the
// job's metrics.
func (j *BookingReminderJob) check(ctx context.Context) error {
	l := j.l.With(logger.TraceFields(ctx)...)

	bookings, err := j.bookings.GetReviewDue(ctx, time.Now())
	if err != nil {
		l.Error("booking review reminder: failed to query ended bookings", zap.Error(err))

		return err //nolint:wrapcheck // logged above
	}

	var failed error

	for _, booking := range bookings {
		if ctx.Err() != nil {
			break
		}

		if err = j.publishEnded(ctx, booking); err != nil {
			failed = err

			// Not marked: the next check tries again.
			l.Warn("booking review reminder: failed to publish an ended booking",
				zap.Error(err), zap.String("booking_id", booking.ID.String()))
		}
	}

	return failed
}

// publishEnded publishes that booking has ended, unless another instance just did.
func (j *BookingReminderJob) publishEnded(ctx context.Context, booking *aggregate.Booking) error {
	//nolint:wrapcheck // the caller only logs it
	return j.tx.WithinTx(ctx, func(ctx context.Context) error {
		due, err := j.bookings.MarkReviewReminded(ctx, booking.ID)
		if err != nil || !due {
			return err
		}

		return j.events.BookingEnded(ctx, booking)
	})
}
