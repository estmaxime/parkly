package redis_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	sharedredis "github.com/estmaxime/parkly/services/shared/cache/redis"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	"github.com/estmaxime/parkly/services/booking-payment/internal/repository/redis"
)

func newTestBooking() *aggregate.Booking {
	now := time.Now().UTC()

	return &aggregate.Booking{
		ID:        entity.NewBookingID(),
		ParkingID: entity.NewParkingID(),
		UserID:    entity.NewUserID(),
		Status:    entity.BookingStatusPending,
		StartTime: now.Add(time.Hour),
		EndTime:   now.Add(3 * time.Hour),
		Price:     entity.Money{AmountCents: 3000, Currency: "EUR"},
		Parking:   entity.ParkingSnapshot{Title: "Garage", Address: "1 Main St", Latitude: 48.1486, Longitude: 17.1077},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func TestBookingRepository_SetAndGetBooking(t *testing.T) {
	t.Parallel()

	repo := redis.NewBookingRepository(newTestRedisClient(t))
	booking := newTestBooking()

	if err := repo.SetBooking(t.Context(), booking); err != nil {
		t.Fatalf("SetBooking: %v", err)
	}

	got, err := repo.GetBookingByID(t.Context(), booking.ID.UUID())
	if err != nil {
		t.Fatalf("GetBookingByID: %v", err)
	}

	if got.ID != booking.ID || got.Price != booking.Price || got.Parking != booking.Parking || got.Status != booking.Status {
		t.Errorf("round trip mismatch: want %+v got %+v", booking, got)
	}
}

func TestBookingRepository_InvalidateBooking(t *testing.T) {
	t.Parallel()

	repo := redis.NewBookingRepository(newTestRedisClient(t))
	booking := newTestBooking()

	if err := repo.SetBooking(t.Context(), booking); err != nil {
		t.Fatalf("SetBooking: %v", err)
	}

	err := repo.SetBookingsByUserID(t.Context(), booking.UserID.UUID(), []*aggregate.Booking{booking})
	if err != nil {
		t.Fatalf("SetBookingsByUserID: %v", err)
	}

	if err = repo.InvalidateBooking(t.Context(), booking.ID.UUID(), booking.UserID.UUID()); err != nil {
		t.Fatalf("InvalidateBooking: %v", err)
	}

	if _, err = repo.GetBookingByID(t.Context(), booking.ID.UUID()); !errors.Is(err, sharedredis.ErrNotFound) {
		t.Errorf("expected ErrNotFound for the booking, got: %v", err)
	}

	if _, err = repo.GetBookingsByUserID(t.Context(), booking.UserID.UUID()); !errors.Is(err, sharedredis.ErrNotFound) {
		t.Errorf("expected ErrNotFound for the list, got: %v", err)
	}
}

func TestBookingRepository_GetBookingByID_NotFound(t *testing.T) {
	t.Parallel()

	repo := redis.NewBookingRepository(newTestRedisClient(t))

	if _, err := repo.GetBookingByID(t.Context(), uuid.New()); !errors.Is(err, sharedredis.ErrNotFound) {
		t.Errorf("expected ErrNotFound for missing key, got: %v", err)
	}
}

func TestBookingRepository_SetGetAndDeleteBookingsByUserID(t *testing.T) {
	t.Parallel()

	repo := redis.NewBookingRepository(newTestRedisClient(t))
	userID := uuid.New()

	if err := repo.SetBookingsByUserID(t.Context(), userID, []*aggregate.Booking{newTestBooking(), newTestBooking()}); err != nil {
		t.Fatalf("SetBookingsByUserID: %v", err)
	}

	got, err := repo.GetBookingsByUserID(t.Context(), userID)
	if err != nil {
		t.Fatalf("GetBookingsByUserID: %v", err)
	}

	if len(got) != 2 {
		t.Errorf("expected 2 bookings, got %d", len(got))
	}

	if err = repo.DeleteBookingsByUserID(t.Context(), userID); err != nil {
		t.Fatalf("DeleteBookingsByUserID: %v", err)
	}

	if _, err = repo.GetBookingsByUserID(t.Context(), userID); !errors.Is(err, sharedredis.ErrNotFound) {
		t.Errorf("expected ErrNotFound after delete, got: %v", err)
	}
}
