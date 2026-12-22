// Package redis caches bookings in Redis.
package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/cache/redis"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service"
)

const (
	bookingKeyPrefix        = "booking:"
	bookingsByUserKeyPrefix = "bookings:user:"
)

var _ service.BookingCache = (*BookingRepository)(nil)

// BookingRepository is the booking cache.
type BookingRepository struct {
	rds *redis.Client
	ttl time.Duration
}

// NewBookingRepository returns a BookingRepository on rds.
func NewBookingRepository(rds *redis.Client) *BookingRepository {
	return &BookingRepository{rds: rds, ttl: bookingTTL}
}

// SetBooking caches a booking.
func (r *BookingRepository) SetBooking(ctx context.Context, booking *aggregate.Booking) error {
	const op = "redis.(BookingRepository).SetBooking"

	if err := r.rds.SetJSON(ctx, bookingKeyPrefix+booking.ID.String(), booking, r.ttl); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// GetBookingByID returns a cached booking; a miss is an error.
func (r *BookingRepository) GetBookingByID(ctx context.Context, id uuid.UUID) (*aggregate.Booking, error) {
	const op = "redis.(BookingRepository).GetBookingByID"

	var booking aggregate.Booking
	if err := r.rds.GetJSON(ctx, bookingKeyPrefix+id.String(), &booking); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &booking, nil
}

// SetBookingsByUserID caches the first page of a user's bookings.
func (r *BookingRepository) SetBookingsByUserID(ctx context.Context, userID uuid.UUID, bookings []*aggregate.Booking) error {
	const op = "redis.(BookingRepository).SetBookingsByUserID"

	if err := r.rds.SetJSON(ctx, bookingsByUserKeyPrefix+userID.String(), bookings, r.ttl); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// GetBookingsByUserID returns the cached first page of a user's bookings; a miss is an error.
func (r *BookingRepository) GetBookingsByUserID(ctx context.Context, userID uuid.UUID) ([]*aggregate.Booking, error) {
	const op = "redis.(BookingRepository).GetBookingsByUserID"

	var bookings []*aggregate.Booking
	if err := r.rds.GetJSON(ctx, bookingsByUserKeyPrefix+userID.String(), &bookings); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return bookings, nil
}

// DeleteBookingsByUserID drops the cached first page of a user's bookings.
func (r *BookingRepository) DeleteBookingsByUserID(ctx context.Context, userID uuid.UUID) error {
	const op = "redis.(BookingRepository).DeleteBookingsByUserID"

	if err := r.rds.Delete(ctx, bookingsByUserKeyPrefix+userID.String()); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// InvalidateBooking drops a cached booking and its driver's cached list.
func (r *BookingRepository) InvalidateBooking(ctx context.Context, bookingID, userID uuid.UUID) error {
	const op = "redis.(BookingRepository).InvalidateBooking"

	if err := r.rds.Delete(ctx, bookingKeyPrefix+bookingID.String(), bookingsByUserKeyPrefix+userID.String()); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
