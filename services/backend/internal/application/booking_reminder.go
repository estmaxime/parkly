package application

import (
	"context"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// BookingEndingReader fetches active bookings whose end_time has already passed.
type BookingEndingReader interface {
	GetActiveEndedBefore(ctx context.Context, cutoff time.Time) ([]*aggregate.Booking, error)
}

// BookingEndNotifMarker tracks which bookings have already received a review notification.
type BookingEndNotifMarker interface {
	IsReviewNotified(ctx context.Context, bookingID uuid.UUID) (bool, error)
	MarkReviewNotified(ctx context.Context, bookingID uuid.UUID, ttl time.Duration) error
}

// BookingEndNotifier dispatches the push notification for a booking that has ended.
type BookingEndNotifier interface {
	NotifyBookingOverReview(ctx context.Context, userID, bookingID, parkingID uuid.UUID)
}

// BookingReminderJob periodically queries active bookings whose end_time has
// passed and sends a review push notification to the booking owner once per booking.
type BookingReminderJob struct {
	reader          BookingEndingReader
	marker          BookingEndNotifMarker
	notifier        BookingEndNotifier
	notificationTTL time.Duration
	checkInterval   time.Duration
	l               *zap.Logger
}

func NewBookingReminderJob(
	reader BookingEndingReader,
	marker BookingEndNotifMarker,
	notifier BookingEndNotifier,
	notificationTTL time.Duration,
	checkInterval time.Duration,
	l *zap.Logger,
) *BookingReminderJob {
	if l == nil {
		l = zap.NewNop()
	}
	return &BookingReminderJob{
		reader:          reader,
		marker:          marker,
		notifier:        notifier,
		notificationTTL: notificationTTL,
		checkInterval:   checkInterval,
		l:               l,
	}
}

// Run starts the reminder loop. It blocks until ctx is cancelled.
func (j *BookingReminderJob) Run(ctx context.Context) {
	j.l.Info("booking review notification job started",
		zap.Duration("notification_ttl", j.notificationTTL),
		zap.Duration("check_interval", j.checkInterval),
	)

	// Run once immediately so bookings that are already over get notified on startup.
	j.tick(ctx)

	ticker := time.NewTicker(j.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			j.l.Info("booking review notification job stopped")
			return
		case <-ticker.C:
			j.tick(ctx)
		}
	}
}

func (j *BookingReminderJob) tick(ctx context.Context) {
	cutoff := time.Now()

	bookings, err := j.reader.GetActiveEndedBefore(ctx, cutoff)
	if err != nil {
		j.l.Error("booking review notification: failed to query ended bookings", zap.Error(err))
		return
	}

	for _, b := range bookings {
		j.processBooking(ctx, b)
	}
}

func (j *BookingReminderJob) processBooking(ctx context.Context, b *aggregate.Booking) {
	alreadySent, err := j.marker.IsReviewNotified(ctx, b.ID.UUID())
	if err != nil {
		j.l.Warn("booking review notification: failed to check notification marker",
			zap.Error(err), zap.String("booking_id", b.ID.String()))
		// Fail open: skip this booking to avoid duplicate sends on uncertain state.
		return
	}
	if alreadySent {
		return
	}

	j.notifier.NotifyBookingOverReview(ctx, b.UserID.UUID(), b.ID.UUID(), b.ParkingID.UUID())

	ttl := j.notificationTTL
	if ttl < j.checkInterval {
		ttl = j.checkInterval
	}
	if err = j.marker.MarkReviewNotified(ctx, b.ID.UUID(), ttl); err != nil {
		j.l.Warn("booking review notification: failed to persist notification marker",
			zap.Error(err), zap.String("booking_id", b.ID.String()))
	}

	j.l.Info("booking review notification dispatched",
		zap.String("booking_id", b.ID.String()),
		zap.String("user_id", b.UserID.String()),
		zap.Time("ended_at", b.EndTime),
	)
}
