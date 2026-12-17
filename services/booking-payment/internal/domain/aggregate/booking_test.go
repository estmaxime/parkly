package aggregate_test

import (
	"errors"
	"testing"
	"time"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/errs"
)

func TestBooking_NewBooking(t *testing.T) {
	t.Parallel()
	start := time.Now().Add(time.Hour)
	end := start.Add(time.Hour)
	testCases := []struct {
		name       string
		start      time.Time
		end        time.Time
		totalPrice float64
		wantErr    error
	}{
		{name: "valid", start: start, end: end, totalPrice: 10},
		{name: "start after end", start: end, end: start, totalPrice: 10, wantErr: errs.ErrInvalidBookingTime},
		{name: "zero price", start: start, end: end, totalPrice: 0, wantErr: errs.ErrInvalidBookingPrice},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			booking, err := aggregate.NewBooking(entity.NewParkingID(), entity.NewUserID(), testCase.start, testCase.end, testCase.totalPrice)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}
			if testCase.wantErr == nil && booking.Status != entity.BookingStatusPending {
				t.Fatalf("expected pending booking, got %s", booking.Status)
			}
		})
	}
}

func TestBooking_StateUpdates(t *testing.T) {
	t.Parallel()
	now := time.Now()
	booking := &aggregate.Booking{
		ID:         entity.NewBookingID(),
		ParkingID:  entity.NewParkingID(),
		UserID:     entity.NewUserID(),
		Status:     entity.BookingStatusPending,
		StartTime:  now.Add(-time.Hour),
		EndTime:    now.Add(time.Hour),
		TotalPrice: 10,
	}

	booking.UpdateStatus()
	if booking.Status != entity.BookingStatusActive || !booking.IsActive() {
		t.Fatalf("expected active booking, got %s", booking.Status)
	}

	booking.EndTime = now.Add(-time.Minute)
	booking.UpdateStatus()
	if booking.Status != entity.BookingStatusCompleted {
		t.Fatalf("expected completed booking, got %s", booking.Status)
	}

	newStart := now.Add(2 * time.Hour)
	booking.UpdateStartTime(newStart)
	if !booking.StartTime.Equal(newStart) {
		t.Fatalf("expected start time update")
	}

	newEnd := now.Add(3 * time.Hour)
	booking.UpdateEndTime(newEnd)
	if !booking.EndTime.Equal(newEnd) {
		t.Fatalf("expected end time update")
	}

	booking.MarkStarted(newStart)
	if booking.Status != entity.BookingStatusActive || !booking.StartTime.Equal(newStart) {
		t.Fatalf("expected mark started, got %+v", booking)
	}

	booking.MarkEnded(newEnd)
	if booking.Status != entity.BookingStatusCompleted || !booking.EndTime.Equal(newEnd) {
		t.Fatalf("expected mark ended, got %+v", booking)
	}

	booking.Cancel()
	if booking.Status != entity.BookingStatusCancelled {
		t.Fatalf("expected cancelled booking, got %s", booking.Status)
	}
}
