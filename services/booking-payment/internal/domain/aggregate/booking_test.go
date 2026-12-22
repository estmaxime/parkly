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
	snapshot := entity.ParkingSnapshot{Title: "Garage", Address: "1 Main St", Latitude: 48.1, Longitude: 17.1}

	testCases := []struct {
		name    string
		start   time.Time
		end     time.Time
		price   entity.Money
		wantErr error
	}{
		{name: "valid", start: start, end: end, price: entity.Money{AmountCents: 1000, Currency: "EUR"}},
		{
			name: "start after end", start: end, end: start, price: entity.Money{AmountCents: 1000, Currency: "EUR"},
			wantErr: errs.ErrInvalidBookingTime,
		},
		{
			name: "start equals end", start: start, end: start, price: entity.Money{AmountCents: 1000, Currency: "EUR"},
			wantErr: errs.ErrInvalidBookingTime,
		},
		{
			name: "zero price", start: start, end: end, price: entity.Money{AmountCents: 0, Currency: "EUR"},
			wantErr: errs.ErrInvalidBookingPrice,
		},
		{
			name: "lowercase currency", start: start, end: end, price: entity.Money{AmountCents: 1000, Currency: "eur"},
			wantErr: errs.ErrInvalidCurrency,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			booking, err := aggregate.NewBooking(entity.NewParkingID(), entity.NewUserID(), entity.NewUserID(),
				testCase.start, testCase.end, testCase.price, snapshot)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("expected error %v, got %v", testCase.wantErr, err)
			}

			if testCase.wantErr != nil {
				return
			}

			if booking.Status != entity.BookingStatusPending {
				t.Fatalf("expected pending booking, got %s", booking.Status)
			}

			if booking.Parking != snapshot || booking.Price != testCase.price {
				t.Fatalf("expected the price and snapshot to be kept, got %+v", booking)
			}
		})
	}
}
