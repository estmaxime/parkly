package service_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service/errs"
	repomocks "github.com/estmaxime/parkly/services/booking-payment/mocks/repository"
)

func newActiveBookingService(t *testing.T) (*service.ActiveBookingService, *repomocks.MockActiveBookingRepository) {
	t.Helper()

	repo := repomocks.NewMockActiveBookingRepository(gomock.NewController(t))

	return service.NewActiveBookingService(repo), repo
}

func TestHasActiveBooking(t *testing.T) {
	t.Parallel()

	svc, repo := newActiveBookingService(t)
	userID, parkingID := uuid.New(), uuid.New()

	repo.EXPECT().HasActiveBooking(gomock.Any(), entity.UserID(userID), entity.ParkingID(parkingID)).Return(true, nil)

	if active, err := svc.HasActiveBooking(t.Context(), userID, parkingID); err != nil || !active {
		t.Errorf("HasActiveBooking = %v, %v", active, err)
	}

	repo.EXPECT().HasActiveBooking(gomock.Any(), gomock.Any(), gomock.Any()).Return(false, errTestDB)

	_, err := svc.HasActiveBooking(t.Context(), userID, parkingID)
	expectErr(t, err, errs.ErrorInternal)
}

func TestBookedParkingIDs(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)

	tests := []struct {
		name         string
		end, wantEnd time.Time
	}{
		{name: "window", end: start.Add(time.Hour), wantEnd: start.Add(time.Hour)},
		{name: "a moment covers a booking that starts then", end: start, wantEnd: start.Add(time.Microsecond)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			svc, repo := newActiveBookingService(t)
			want := uuid.New()
			repo.EXPECT().GetBookedParkingIDsInRange(gomock.Any(), start, tt.wantEnd).Return([]uuid.UUID{want}, nil)

			ids, err := svc.BookedParkingIDs(t.Context(), start, tt.end)
			if err != nil || len(ids) != 1 || ids[0] != want {
				t.Errorf("BookedParkingIDs = %v, %v", ids, err)
			}
		})
	}
}
