package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	pkgredis "github.com/PureTeamLead/parkly/pkg/cache/redis"
	"github.com/google/uuid"
)

const (
	bookingKeyPrefix         = "booking:"
	bookingsByUserKeyPrefix  = "bookings:user:"
	bookingReviewNotifPrefix = "booking_review_notif:"
)

type BookingRepository struct {
	rds *pkgredis.RedisClient
	ttl time.Duration
}

func NewBookingRepository(rds *pkgredis.RedisClient) *BookingRepository {
	return &BookingRepository{rds: rds, ttl: bookingTTL}
}

func (r *BookingRepository) SetBooking(ctx context.Context, booking *aggregate.Booking) error {
	const op = "redis.(BookingRepository).SetBooking"
	if err := r.rds.SetJSON(ctx, bookingKeyPrefix+booking.ID.String(), booking, r.ttl); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *BookingRepository) GetBookingByID(ctx context.Context, id uuid.UUID) (*aggregate.Booking, error) {
	const op = "redis.(BookingRepository).GetBookingByID"
	var booking aggregate.Booking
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

func (r *BookingRepository) SetBookingsByUserID(ctx context.Context, userID uuid.UUID, bookings []*aggregate.Booking) error {
	const op = "redis.(BookingRepository).SetBookingsByUserID"
	if err := r.rds.SetJSON(ctx, bookingsByUserKeyPrefix+userID.String(), bookings, r.ttl); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *BookingRepository) GetBookingsByUserID(ctx context.Context, userID uuid.UUID) ([]*aggregate.Booking, error) {
	const op = "redis.(BookingRepository).GetBookingsByUserID"
	var bookings []*aggregate.Booking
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

// IsReviewNotified reports whether the review notification has already been sent for bookingID.
func (r *BookingRepository) IsReviewNotified(ctx context.Context, bookingID uuid.UUID) (bool, error) {
	const op = "redis.(BookingRepository).IsReviewNotified"
	ok, err := r.rds.Exists(ctx, bookingReviewNotifPrefix+bookingID.String())
	if err != nil {
		return false, fmt.Errorf("%s: %w", op, err)
	}
	return ok, nil
}

// MarkReviewNotified records that the review notification has been dispatched for bookingID.
func (r *BookingRepository) MarkReviewNotified(ctx context.Context, bookingID uuid.UUID, ttl time.Duration) error {
	const op = "redis.(BookingRepository).MarkReviewNotified"
	if err := r.rds.Set(ctx, bookingReviewNotifPrefix+bookingID.String(), "1", ttl); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}
