package application

import (
	"context"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// BookingEndingReader fetches active bookings whose end_time falls in (now, cutoff].
type BookingEndingReader interface {
	GetActiveEndingBefore(ctx context.Context, cutoff time.Time) ([]*aggregate.Booking, error)
}

// BookingEndNotifMarker tracks which bookings have already received an ending notification.
type BookingEndNotifMarker interface {
	IsEndNotified(ctx context.Context, bookingID uuid.UUID) (bool, error)
	MarkEndNotified(ctx context.Context, bookingID uuid.UUID, ttl time.Duration) error
}

// BookingEndNotifier dispatches the push notification for a booking that is about to end.
type BookingEndNotifier interface {
	NotifyBookingEnding(ctx context.Context, userID, bookingID, parkingID uuid.UUID, endTime time.Time)
}

// BookingReminderJob periodically queries active bookings ending soon and sends
// a push notification to the booking owner once per booking.
type BookingReminderJob struct {
	reader        BookingEndingReader
	marker        BookingEndNotifMarker
	notifier      BookingEndNotifier
	notifyBefore  time.Duration
	checkInterval time.Duration
	l             *zap.Logger
}

func NewBookingReminderJob(
	reader BookingEndingReader,
	marker BookingEndNotifMarker,
	notifier BookingEndNotifier,
	notifyBefore time.Duration,
	checkInterval time.Duration,
	l *zap.Logger,
) *BookingReminderJob {
	if l == nil {
		l = zap.NewNop()
	}
	return &BookingReminderJob{
		reader:        reader,
		marker:        marker,
		notifier:      notifier,
		notifyBefore:  notifyBefore,
		checkInterval: checkInterval,
		l:             l,
	}
}

// Run starts the reminder loop. It blocks until ctx is cancelled.
func (j *BookingReminderJob) Run(ctx context.Context) {
	j.l.Info("booking reminder job started",
		zap.Duration("notify_before", j.notifyBefore),
		zap.Duration("check_interval", j.checkInterval),
	)

	// Run once immediately so bookings that are already in window get notified on startup.
	j.tick(ctx)

	ticker := time.NewTicker(j.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			j.l.Info("booking reminder job stopped")
			return
		case <-ticker.C:
			j.tick(ctx)
		}
	}
}

func (j *BookingReminderJob) tick(ctx context.Context) {
	cutoff := time.Now().Add(j.notifyBefore)

	bookings, err := j.reader.GetActiveEndingBefore(ctx, cutoff)
	if err != nil {
		j.l.Error("booking reminder: failed to query ending bookings", zap.Error(err))
		return
	}

	for _, b := range bookings {
		j.processBooking(ctx, b)
	}
}

func (j *BookingReminderJob) processBooking(ctx context.Context, b *aggregate.Booking) {
	alreadySent, err := j.marker.IsEndNotified(ctx, b.ID.UUID())
	if err != nil {
		j.l.Warn("booking reminder: failed to check notification marker",
			zap.Error(err), zap.String("booking_id", b.ID.String()))
		// Fail open: skip this booking to avoid duplicate sends on uncertain state.
		return
	}
	if alreadySent {
		return
	}

	j.notifier.NotifyBookingEnding(ctx, b.UserID.UUID(), b.ID.UUID(), b.ParkingID.UUID(), b.EndTime)

	// TTL = remaining booking time + one full check interval as buffer.
	// The key expires naturally after the booking ends, preventing stale accumulation.
	ttl := time.Until(b.EndTime) + j.checkInterval
	if err = j.marker.MarkEndNotified(ctx, b.ID.UUID(), ttl); err != nil {
		j.l.Warn("booking reminder: failed to persist notification marker",
			zap.Error(err), zap.String("booking_id", b.ID.String()))
	}

	j.l.Info("booking reminder: end notification dispatched",
		zap.String("booking_id", b.ID.String()),
		zap.String("user_id", b.UserID.String()),
		zap.Time("end_time", b.EndTime),
	)
}
