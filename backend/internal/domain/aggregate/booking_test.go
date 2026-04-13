package aggregate_test

import (
	"testing"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/domain/errs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validBooking(t *testing.T) *aggregate.Booking {
	t.Helper()
	now := time.Now()
	b, err := aggregate.NewBooking(
		entity.NewParkingID(),
		entity.NewUserID(),
		now.Add(time.Hour),
		now.Add(3*time.Hour),
		15.0,
	)
	require.NoError(t, err)
	return b
}

func TestNewBooking(t *testing.T) {
	t.Parallel()

	now := time.Now()

	tests := []struct {
		name       string
		startTime  time.Time
		endTime    time.Time
		totalPrice float64
		wantErr    error
	}{
		{
			name:       "success",
			startTime:  now.Add(time.Hour),
			endTime:    now.Add(3 * time.Hour),
			totalPrice: 25.0,
		},
		{
			name:       "start after end",
			startTime:  now.Add(3 * time.Hour),
			endTime:    now.Add(time.Hour),
			totalPrice: 10.0,
			wantErr:    errs.ErrInvalidBookingTime,
		},
		{
			name:       "start equal to end is accepted",
			startTime:  now.Add(time.Hour),
			endTime:    now.Add(time.Hour),
			totalPrice: 10.0,
		},
		{
			name:       "zero price",
			startTime:  now.Add(time.Hour),
			endTime:    now.Add(3 * time.Hour),
			totalPrice: 0,
			wantErr:    errs.ErrInvalidBookingPrice,
		},
		{
			name:       "negative price",
			startTime:  now.Add(time.Hour),
			endTime:    now.Add(3 * time.Hour),
			totalPrice: -5.0,
			wantErr:    errs.ErrInvalidBookingPrice,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b, err := aggregate.NewBooking(
				entity.NewParkingID(),
				entity.NewUserID(),
				tt.startTime,
				tt.endTime,
				tt.totalPrice,
			)
			if tt.wantErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, b)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, b)
			assert.Equal(t, entity.BookingStatusPending, b.Status)
			assert.Equal(t, tt.totalPrice, b.TotalPrice)
			assert.NotEmpty(t, b.ID)
		})
	}
}

func TestBooking_Cancel(t *testing.T) {
	t.Parallel()
	b := validBooking(t)
	b.Cancel()
	assert.Equal(t, entity.BookingStatusCancelled, b.Status)
}

func TestBooking_MarkStarted(t *testing.T) {
	t.Parallel()
	b := validBooking(t)
	startTime := time.Now()
	b.MarkStarted(startTime)
	assert.Equal(t, entity.BookingStatusActive, b.Status)
	assert.Equal(t, startTime, b.StartTime)
}

func TestBooking_MarkEnded(t *testing.T) {
	t.Parallel()
	b := validBooking(t)
	b.MarkStarted(time.Now().Add(-time.Hour))
	endTime := time.Now()
	b.MarkEnded(endTime)
	assert.Equal(t, entity.BookingStatusCompleted, b.Status)
	assert.Equal(t, endTime, b.EndTime)
}

func TestBooking_IsActive(t *testing.T) {
	t.Parallel()

	b := validBooking(t)
	assert.False(t, b.IsActive())

	b.MarkStarted(time.Now())
	assert.True(t, b.IsActive())

	b.MarkEnded(time.Now())
	assert.False(t, b.IsActive())
}

func TestBooking_UpdateStatus(t *testing.T) {
	t.Parallel()

	t.Run("pending before start stays pending", func(t *testing.T) {
		t.Parallel()
		b := validBooking(t) // start = now+1h, end = now+3h
		b.UpdateStatus()
		assert.Equal(t, entity.BookingStatusPending, b.Status)
	})

	t.Run("pending after start becomes active", func(t *testing.T) {
		t.Parallel()
		now := time.Now()
		b, err := aggregate.NewBooking(
			entity.NewParkingID(),
			entity.NewUserID(),
			now.Add(-time.Hour),   // start in the past
			now.Add(time.Hour),    // end in the future
			10.0,
		)
		require.NoError(t, err)
		b.UpdateStatus()
		assert.Equal(t, entity.BookingStatusActive, b.Status)
	})

	t.Run("active after end becomes completed", func(t *testing.T) {
		t.Parallel()
		now := time.Now()
		b, err := aggregate.NewBooking(
			entity.NewParkingID(),
			entity.NewUserID(),
			now.Add(-2*time.Hour), // start in the past
			now.Add(-time.Hour),   // end also in the past
			10.0,
		)
		require.NoError(t, err)
		b.UpdateStatus() // pending -> active
		b.UpdateStatus() // active -> completed
		assert.Equal(t, entity.BookingStatusCompleted, b.Status)
	})
}

func TestBooking_UpdateStartTime(t *testing.T) {
	t.Parallel()
	b := validBooking(t)
	newStart := time.Now().Add(2 * time.Hour)
	b.UpdateStartTime(newStart)
	assert.Equal(t, newStart, b.StartTime)
}

func TestBooking_UpdateEndTime(t *testing.T) {
	t.Parallel()
	b := validBooking(t)
	newEnd := time.Now().Add(5 * time.Hour)
	b.UpdateEndTime(newEnd)
	assert.Equal(t, newEnd, b.EndTime)
}
