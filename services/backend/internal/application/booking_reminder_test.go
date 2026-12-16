package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/PureTeamLead/parkly/internal/application"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repomocks "github.com/PureTeamLead/parkly/mocks/repository"
	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestBookingReminder_RunDispatchesReviewNotificationOnce(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	reader := repomocks.NewMockBookingEndingReader(ctrl)
	marker := repomocks.NewMockBookingEndNotifMarker(ctrl)
	notifier := repomocks.NewMockBookingEndNotifier(ctrl)
	notificationTTL := time.Minute
	checkInterval := 5 * time.Minute
	job := application.NewBookingReminderJob(reader, marker, notifier, notificationTTL, checkInterval, zap.NewNop())
	bookingID := uuid.New()
	userID := uuid.New()
	parkingID := uuid.New()
	booking := testBooking(bookingID, userID, parkingID, entity.BookingStatusActive)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reader.EXPECT().GetActiveEndedBefore(ctx, gomock.Any()).Return([]*aggregate.Booking{booking}, nil)
	marker.EXPECT().IsReviewNotified(ctx, bookingID).Return(false, nil)
	notifier.EXPECT().NotifyBookingOverReview(ctx, userID, bookingID, parkingID)
	marker.EXPECT().
		MarkReviewNotified(ctx, bookingID, checkInterval).
		DoAndReturn(func(context.Context, uuid.UUID, time.Duration) error {
			cancel()
			return nil
		})

	job.Run(ctx)
}

func TestBookingReminder_RunSkipsAlreadyNotifiedBooking(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	reader := repomocks.NewMockBookingEndingReader(ctrl)
	marker := repomocks.NewMockBookingEndNotifMarker(ctrl)
	notifier := repomocks.NewMockBookingEndNotifier(ctrl)
	job := application.NewBookingReminderJob(reader, marker, notifier, time.Hour, time.Minute, zap.NewNop())
	bookingID := uuid.New()
	userID := uuid.New()
	parkingID := uuid.New()
	booking := testBooking(bookingID, userID, parkingID, entity.BookingStatusActive)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reader.EXPECT().GetActiveEndedBefore(ctx, gomock.Any()).Return([]*aggregate.Booking{booking}, nil)
	marker.EXPECT().
		IsReviewNotified(ctx, bookingID).
		DoAndReturn(func(context.Context, uuid.UUID) (bool, error) {
			cancel()
			return true, nil
		})

	job.Run(ctx)
}

func TestBookingReminder_ReaderErrorSkipsTick(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	reader := repomocks.NewMockBookingEndingReader(ctrl)
	job := application.NewBookingReminderJob(reader, nil, nil, time.Hour, time.Minute, zap.NewNop())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reader.EXPECT().
		GetActiveEndedBefore(ctx, gomock.Any()).
		DoAndReturn(func(context.Context, time.Time) ([]*aggregate.Booking, error) {
			cancel()
			return nil, errors.New("db error")
		})

	// Run should not panic or call processBooking — reader error causes early return.
	job.Run(ctx)
}

func TestBookingReminder_MarkerIsReviewNotifiedErrorSkipsBooking(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	reader := repomocks.NewMockBookingEndingReader(ctrl)
	marker := repomocks.NewMockBookingEndNotifMarker(ctrl)
	// notifier should NOT be called when IsReviewNotified errors
	job := application.NewBookingReminderJob(reader, marker, nil, time.Hour, time.Minute, zap.NewNop())
	bookingID := uuid.New()
	userID := uuid.New()
	parkingID := uuid.New()
	booking := testBooking(bookingID, userID, parkingID, entity.BookingStatusActive)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reader.EXPECT().GetActiveEndedBefore(ctx, gomock.Any()).Return([]*aggregate.Booking{booking}, nil)
	marker.EXPECT().
		IsReviewNotified(ctx, bookingID).
		DoAndReturn(func(context.Context, uuid.UUID) (bool, error) {
			cancel()
			return false, errors.New("redis error")
		})

	job.Run(ctx)
}

func TestBookingReminder_MarkNotifiedErrorLogsAndContinues(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	reader := repomocks.NewMockBookingEndingReader(ctrl)
	marker := repomocks.NewMockBookingEndNotifMarker(ctrl)
	notifier := repomocks.NewMockBookingEndNotifier(ctrl)
	job := application.NewBookingReminderJob(reader, marker, notifier, time.Hour, 5*time.Minute, zap.NewNop())
	bookingID := uuid.New()
	userID := uuid.New()
	parkingID := uuid.New()
	booking := testBooking(bookingID, userID, parkingID, entity.BookingStatusActive)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reader.EXPECT().GetActiveEndedBefore(ctx, gomock.Any()).Return([]*aggregate.Booking{booking}, nil)
	marker.EXPECT().IsReviewNotified(ctx, bookingID).Return(false, nil)
	notifier.EXPECT().NotifyBookingOverReview(ctx, userID, bookingID, parkingID)
	marker.EXPECT().
		MarkReviewNotified(ctx, bookingID, time.Hour).
		DoAndReturn(func(context.Context, uuid.UUID, time.Duration) error {
			cancel()
			return errors.New("redis write error")
		})

	// Should not panic — error is logged and the loop exits via ctx cancellation.
	job.Run(ctx)
}

func TestBookingReminder_NilLoggerDoesNotPanic(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	reader := repomocks.NewMockBookingEndingReader(ctrl)
	marker := repomocks.NewMockBookingEndNotifMarker(ctrl)
	notifier := repomocks.NewMockBookingEndNotifier(ctrl)
	// Passing nil logger should be replaced by zap.NewNop() inside constructor.
	job := application.NewBookingReminderJob(reader, marker, notifier, time.Hour, time.Minute, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reader.EXPECT().
		GetActiveEndedBefore(ctx, gomock.Any()).
		DoAndReturn(func(context.Context, time.Time) ([]*aggregate.Booking, error) {
			cancel()
			return nil, nil
		})

	job.Run(ctx)
}

func TestBookingReminder_RunCancelledBeforeFirstTick(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	reader := repomocks.NewMockBookingEndingReader(ctrl)
	job := application.NewBookingReminderJob(reader, nil, nil, time.Hour, time.Hour, zap.NewNop())

	// Even with a pre-cancelled ctx, Run calls tick once immediately.
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // already cancelled

	reader.EXPECT().GetActiveEndedBefore(gomock.Any(), gomock.Any()).Return(nil, nil).MaxTimes(1)

	job.Run(ctx)
}
