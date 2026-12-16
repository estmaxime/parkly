package redis_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/redis"
	pkgredis "github.com/PureTeamLead/parkly/pkg/cache/redis"
)

func newTestBooking() *aggregate.Booking {
	now := time.Now().UTC()
	return &aggregate.Booking{
		ID:         entity.BookingID(uuid.New()),
		ParkingID:  entity.ParkingID(uuid.New()),
		UserID:     entity.UserID(uuid.New()),
		Status:     entity.BookingStatusPending,
		StartTime:  now.Add(time.Hour),
		EndTime:    now.Add(3 * time.Hour),
		TotalPrice: 30.0,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}

func TestBookingRepository_SetAndGetBooking(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewBookingRepository(cl)
	ctx := context.Background()

	booking := newTestBooking()

	if err := repo.SetBooking(ctx, booking); err != nil {
		t.Fatalf("SetBooking: %v", err)
	}

	got, err := repo.GetBookingByID(ctx, uuid.UUID(booking.ID))
	if err != nil {
		t.Fatalf("GetBookingByID: %v", err)
	}
	if got.TotalPrice != booking.TotalPrice {
		t.Errorf("TotalPrice mismatch: want %v got %v", booking.TotalPrice, got.TotalPrice)
	}
}

func TestBookingRepository_DeleteBooking(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewBookingRepository(cl)
	ctx := context.Background()

	booking := newTestBooking()

	if err := repo.SetBooking(ctx, booking); err != nil {
		t.Fatalf("SetBooking: %v", err)
	}
	if err := repo.DeleteBooking(ctx, uuid.UUID(booking.ID)); err != nil {
		t.Fatalf("DeleteBooking: %v", err)
	}

	_, err := repo.GetBookingByID(ctx, uuid.UUID(booking.ID))
	if !errors.Is(err, pkgredis.ErrNotFound) {
		t.Errorf("expected ErrNotFound after delete, got: %v", err)
	}
}

func TestBookingRepository_GetBookingByID_NotFound(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewBookingRepository(cl)
	ctx := context.Background()

	_, err := repo.GetBookingByID(ctx, uuid.New())
	if !errors.Is(err, pkgredis.ErrNotFound) {
		t.Errorf("expected ErrNotFound for missing key, got: %v", err)
	}
}

func TestBookingRepository_SetAndGetBookingsByUserID(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewBookingRepository(cl)
	ctx := context.Background()

	userID := uuid.New()
	bookings := []*aggregate.Booking{newTestBooking(), newTestBooking()}

	if err := repo.SetBookingsByUserID(ctx, userID, bookings); err != nil {
		t.Fatalf("SetBookingsByUserID: %v", err)
	}

	got, err := repo.GetBookingsByUserID(ctx, userID)
	if err != nil {
		t.Fatalf("GetBookingsByUserID: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("expected 2 bookings, got %d", len(got))
	}
}

func TestBookingRepository_IsReviewNotified(t *testing.T) {
	t.Parallel()

	cl := newTestRedisClient(t)
	repo := redis.NewBookingRepository(cl)
	ctx := context.Background()

	bookingID := uuid.New()

	ok, err := repo.IsReviewNotified(ctx, bookingID)
	if err != nil {
		t.Fatalf("IsReviewNotified: %v", err)
	}
	if ok {
		t.Error("expected false before marking notified")
	}

	if err = repo.MarkReviewNotified(ctx, bookingID, time.Minute); err != nil {
		t.Fatalf("MarkReviewNotified: %v", err)
	}

	ok, err = repo.IsReviewNotified(ctx, bookingID)
	if err != nil {
		t.Fatalf("IsReviewNotified: %v", err)
	}
	if !ok {
		t.Error("expected true after marking notified")
	}
}
