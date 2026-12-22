package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/estmaxime/parkly/services/find-parking/internal/service"
	"github.com/estmaxime/parkly/services/find-parking/internal/service/dto"
	"github.com/estmaxime/parkly/services/find-parking/internal/service/errs"
	repomocks "github.com/estmaxime/parkly/services/find-parking/mocks/repository"
)

type fixture struct {
	svc            *service.SearchService
	repo           *repomocks.MockSearchRepository
	bookingPayment *repomocks.MockBookingPaymentService
}

func newFixture(t *testing.T) fixture {
	t.Helper()

	ctrl := gomock.NewController(t)
	repo := repomocks.NewMockSearchRepository(ctrl)
	bookingPayment := repomocks.NewMockBookingPaymentService(ctrl)

	return fixture{svc: service.NewSearchService(repo, bookingPayment, nil), repo: repo, bookingPayment: bookingPayment}
}

func query(start, end *time.Time) dto.SearchQuery {
	return dto.SearchQuery{
		Latitude: 50.4501, Longitude: 30.5234, RadiusM: 1200,
		Text: nil, SpotTypes: nil, VehicleSizes: nil, MinHourlyPrice: nil, MaxHourlyPrice: nil,
		StartTime: start, EndTime: end,
		SortBy: dto.SortByDistance, Desc: false, Limit: 20, Offset: 0,
	}
}

// expectAppError fails t unless err is an AppError for sentinel, and returns
// the message it shows the client.
func expectAppError(t *testing.T, err, sentinel error) string {
	t.Helper()

	var appErr *errs.AppError
	if !errors.As(err, &appErr) || !errors.Is(err, sentinel) {
		t.Fatalf("expected an AppError for %v, got %v", sentinel, err)
	}

	return appErr.Message
}

func TestSearchWithWindow(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	end := start.Add(9 * time.Hour)

	t.Run("leaves out the listings booked during the window", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		booked := []uuid.UUID{uuid.New(), uuid.New()}
		found := []dto.ParkingSummary{{ID: uuid.New()}}

		f.bookingPayment.EXPECT().BookedParkingIDs(gomock.Any(), start, end).Return(booked, nil)
		f.repo.EXPECT().Search(gomock.Any(), query(&start, &end), booked).Return(found, nil)

		got, err := f.svc.Search(t.Context(), query(&start, &end))
		if err != nil || len(got) != 1 || got[0].ID != found[0].ID {
			t.Fatalf("got %v, %v", got, err)
		}
	})

	t.Run("fails when booking-payment can't answer", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.bookingPayment.EXPECT().BookedParkingIDs(gomock.Any(), start, end).
			Return(nil, errs.ErrDependencyUnavailable("Try again later.", errors.New("no contract")))

		_, err := f.svc.Search(t.Context(), query(&start, &end))
		if msg := expectAppError(t, err, errs.ErrorDependencyUnavailable); msg != "Try again later." {
			t.Fatalf("unexpected message %q", msg)
		}
	})

	t.Run("an unknown failure of booking-payment is internal", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.bookingPayment.EXPECT().BookedParkingIDs(gomock.Any(), start, end).Return(nil, errors.New("boom"))

		_, err := f.svc.Search(t.Context(), query(&start, &end))
		if msg := expectAppError(t, err, errs.ErrorInternal); strings.Contains(msg, "boom") {
			t.Fatalf("internal cause leaked: %q", msg)
		}
	})

	for name, window := range map[string][2]*time.Time{
		"only a start":          {&start, nil},
		"only an end":           {nil, &end},
		"an end before start":   {&end, &start},
		"an end equal to start": {&start, &start},
	} {
		t.Run(name+" is invalid input", func(t *testing.T) {
			t.Parallel()

			f := newFixture(t) // neither booking-payment nor the index is asked

			_, err := f.svc.Search(t.Context(), query(window[0], window[1]))
			if msg := expectAppError(t, err, errs.ErrorInvalidInput); !strings.Contains(msg, "end_time") {
				t.Fatalf("the message must name the parameter: %q", msg)
			}
		})
	}
}

func TestSearchWithoutWindow(t *testing.T) {
	t.Parallel()

	t.Run("leaves out the listings booked right now", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		booked := []uuid.UUID{uuid.New()}

		before := time.Now()

		f.bookingPayment.EXPECT().BookedParkingIDs(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, start, end time.Time) ([]uuid.UUID, error) {
				if !start.Equal(end) || start.Before(before) || start.After(time.Now()) {
					t.Errorf("expected the current moment twice, got %v..%v", start, end)
				}

				return booked, nil
			})
		f.repo.EXPECT().Search(gomock.Any(), query(nil, nil), booked).Return(nil, nil)

		if _, err := f.svc.Search(t.Context(), query(nil, nil)); err != nil {
			t.Fatalf("Search: %v", err)
		}
	})

	t.Run("still answers when booking-payment can't", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		found := []dto.ParkingSummary{{ID: uuid.New()}}

		f.bookingPayment.EXPECT().BookedParkingIDs(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, errs.ErrDependencyUnavailable("Try again later.", errors.New("no contract")))
		f.repo.EXPECT().Search(gomock.Any(), query(nil, nil), gomock.Nil()).Return(found, nil)

		got, err := f.svc.Search(t.Context(), query(nil, nil))
		if err != nil || len(got) != 1 {
			t.Fatalf("got %v, %v", got, err)
		}
	})

	t.Run("an index failure is internal and hides the cause", func(t *testing.T) {
		t.Parallel()

		f := newFixture(t)
		f.bookingPayment.EXPECT().BookedParkingIDs(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil)
		f.repo.EXPECT().Search(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("connection refused 10.0.0.7"))

		_, err := f.svc.Search(t.Context(), query(nil, nil))

		msg := expectAppError(t, err, errs.ErrorInternal)
		if strings.Contains(msg, "10.0.0.7") || !strings.Contains(err.Error(), "10.0.0.7") {
			t.Fatalf("the cause belongs in the log, not the message: %q / %q", msg, err.Error())
		}
	})
}
