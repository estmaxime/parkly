package application

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/estmaxime/parkly/internal/domain/aggregate"
)

// refundGrace is how long a booking has been called off before RefundJob
// refunds it. A cancel or reject changes the status, then refunds, and puts the
// status back if the refund fails. The job must not refund a booking while that
// request may still make it stand again, so this is well above the longest time
// the request's Stripe calls can take (80 seconds a try, three tries a call).
const refundGrace = 15 * time.Minute

// RefundOwedReader finds the bookings whose drivers are owed a refund.
type RefundOwedReader interface {
	// GetRefundOwed returns the bookings cancelled or rejected at or before
	// calledOffBefore that still have a paid payment, deleted ones included.
	GetRefundOwed(ctx context.Context, calledOffBefore time.Time) ([]*aggregate.Booking, error)
}

// OwedPaymentRefunder refunds the paid payment of a booking that is called off,
// at most once however often it is asked. It fails when it can't tell which
// payment that is.
type OwedPaymentRefunder interface {
	RefundOwedPayment(ctx context.Context, booking *aggregate.Booking) error
}

// RefundJob refunds the called-off bookings that still have a paid payment, so
// no refund is lost: one that failed, or never ran because the service stopped,
// after a confirm rejected the booking, and a payment that succeeded only after
// the booking was cancelled or rejected.
//
// What is owed is read from the bookings and payments themselves, so there is
// no queue to keep. Several instances may run the job at once: a refund has the
// same idempotency key each time.
type RefundJob struct {
	reader        RefundOwedReader
	refunder      OwedPaymentRefunder
	checkInterval time.Duration
	l             *zap.Logger
}

// NewRefundJob returns a job that checks every checkInterval.
func NewRefundJob(
	reader RefundOwedReader, refunder OwedPaymentRefunder, checkInterval time.Duration, l *zap.Logger,
) *RefundJob {
	if l == nil {
		l = zap.NewNop()
	}

	return &RefundJob{reader: reader, refunder: refunder, checkInterval: checkInterval, l: l}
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
	bookings, err := j.reader.GetRefundOwed(ctx, time.Now().Add(-refundGrace))
	if err != nil {
		j.l.Error("refund job: failed to list the bookings that are owed a refund", zap.Error(err))

		return
	}

	for _, booking := range bookings {
		if ctx.Err() != nil {
			return
		}

		if err = j.refunder.RefundOwedPayment(ctx, booking); err != nil {
			// Still owed: the next check tries again, and logs this again until it succeeds.
			j.l.Error("refund job: failed to refund a called-off booking",
				zap.Error(err), zap.String("booking_id", booking.ID.String()), zap.String("user_id", booking.UserID.String()))

			continue
		}

		j.l.Info("refund job: refunded a called-off booking",
			zap.String("booking_id", booking.ID.String()), zap.String("user_id", booking.UserID.String()))
	}
}
