package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	pkgredis "github.com/PureTeamLead/parkly/pkg/cache/redis"
	"github.com/google/uuid"
)

const (
	bookingKeyPrefix        = "booking:"
	bookingsByUserKeyPrefix = "bookings:user:"
)

type BookingRepository struct {
	rds *pkgredis.RedisClient
	ttl time.Duration
}

func NewBookingRepository(rds *pkgredis.RedisClient, ttl time.Duration) *BookingRepository {
	return &BookingRepository{rds: rds, ttl: ttl}
}

func (r *BookingRepository) SetBooking(ctx context.Context, booking *aggregates.Booking) error {
	const op = "redis.(BookingRepository).SetBooking"
	if err := r.rds.SetJSON(ctx, bookingKeyPrefix+booking.ID.String(), booking, r.ttl); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *BookingRepository) GetBookingByID(ctx context.Context, id uuid.UUID) (*aggregates.Booking, error) {
	const op = "redis.(BookingRepository).GetBookingByID"
	var booking aggregates.Booking
	if err := r.rds.GetJSON(ctx, bookingKeyPrefix+id.String(), &booking); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return &booking, nil
}

func (r *BookingRepository) DeleteBooking(ctx context.Context, id uuid.UUID) error {
	const op = "redis.(BookingRepository).DeleteBooking"
	if err := r.rds.Delete(ctx, bookingKeyPrefix+id.String()); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *BookingRepository) SetBookingsByUserID(ctx context.Context, userID uuid.UUID, bookings []*aggregates.Booking) error {
	const op = "redis.(BookingRepository).SetBookingsByUserID"
	if err := r.rds.SetJSON(ctx, bookingsByUserKeyPrefix+userID.String(), bookings, r.ttl); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *BookingRepository) GetBookingsByUserID(ctx context.Context, userID uuid.UUID) ([]*aggregates.Booking, error) {
	const op = "redis.(BookingRepository).GetBookingsByUserID"
	var bookings []*aggregates.Booking
	if err := r.rds.GetJSON(ctx, bookingsByUserKeyPrefix+userID.String(), &bookings); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return bookings, nil
}

func (r *BookingRepository) DeleteBookingsByUserID(ctx context.Context, userID uuid.UUID) error {
	const op = "redis.(BookingRepository).DeleteBookingsByUserID"
	if err := r.rds.Delete(ctx, bookingsByUserKeyPrefix+userID.String()); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *BookingRepository) InvalidateBooking(ctx context.Context, bookingID uuid.UUID, userID uuid.UUID) error {
	const op = "redis.(BookingRepository).InvalidateBooking"
	if err := r.rds.Delete(ctx, bookingKeyPrefix+bookingID.String(), bookingsByUserKeyPrefix+userID.String()); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}
