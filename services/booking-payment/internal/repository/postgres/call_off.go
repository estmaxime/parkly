package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	sq "github.com/Masterminds/squirrel"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
)

// Which open bookings to cancel, by the id $1.
const (
	ofAccount = "(user_id = $1::uuid or owner_id = $1::uuid)"
	ofListing = "parking_id = $1::uuid"
)

// openBookings matches the bookings that still take place ($2 is now), of an account or a listing.
const openBookings = "deleted_at is null and status in ('pending', 'active') and end_time > $2::timestamptz and "

// CallOff cancels or rejects a booking (to) and marks its event as pending. It fails like ChangeStatus.
func (r *BookingRepository) CallOff(
	ctx context.Context, bookingID entity.BookingID, from, to entity.BookingStatus, reason entity.CallOffReason,
) error {
	const op = "postgres.(BookingRepository).CallOff"

	query, args, err := r.changeStatus(bookingID, from, to).
		Set(calledOffReasonColumn, string(reason)).
		Set(callOffEventPendingColumn, true).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	tag, err := r.db.Exec(ctx, query, args...)

	return changeStatusResult(op, tag, err)
}

// UndoCallOff gives a called-off booking its previous status back, as long as its event isn't published.
// It fails like ChangeStatus, or with ErrBookingSlotTaken when the booking was active and another one
// has its slot now. Becoming active again takes the same lock as a confirm.
func (r *BookingRepository) UndoCallOff(
	ctx context.Context, bookingID entity.BookingID, calledOff, previous entity.BookingStatus,
) error {
	const op = "postgres.(BookingRepository).UndoCallOff"

	query, args, err := r.changeStatus(bookingID, calledOff, previous).
		Set(calledOffReasonColumn, nil).
		Set(callOffEventPendingColumn, false).
		Where(sq.Eq{callOffEventPendingColumn: true}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	if previous != entity.BookingStatusActive {
		tag, execErr := r.db.Exec(ctx, query, args...)

		return changeStatusResult(op, tag, execErr)
	}

	err = r.db.InTx(ctx, postgres.ReadCommitted, func(tx pgx.Tx) error {
		return activate(ctx, tx, bookingID, query, args)
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// FinishCallOff records that a called-off booking's event is published, and reports whether it still had
// to be. A deleted booking is included.
func (r *BookingRepository) FinishCallOff(ctx context.Context, bookingID entity.BookingID) (bool, error) {
	const op = "postgres.(BookingRepository).FinishCallOff"

	query, args, err := r.db.Builder.
		Update(bookingTable).
		Set(callOffEventPendingColumn, false).
		Where(sq.Eq{idColumn: bookingID.UUID(), callOffEventPendingColumn: true}).
		ToSql()
	if err != nil {
		return false, fmt.Errorf("%s: build query: %w", op, err)
	}

	tag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return false, translate(op, err)
	}

	return tag.RowsAffected() > 0, nil
}

// CancelOpenByAccount cancels the bookings that a user made, or that are on their listings, and that
// aren't over at now. It returns them.
func (r *BookingRepository) CancelOpenByAccount(
	ctx context.Context, userID entity.UserID, reason entity.CallOffReason, now time.Time,
) ([]*aggregate.Booking, error) {
	return r.cancelOpen(ctx, "postgres.(BookingRepository).CancelOpenByAccount", ofAccount, userID.UUID(), reason, now)
}

// CancelOpenByParking cancels the bookings of a listing that aren't over at now, and returns them.
func (r *BookingRepository) CancelOpenByParking(
	ctx context.Context, parkingID entity.ParkingID, reason entity.CallOffReason, now time.Time,
) ([]*aggregate.Booking, error) {
	return r.cancelOpen(ctx, "postgres.(BookingRepository).CancelOpenByParking", ofListing, parkingID.UUID(), reason, now)
}

// cancelOpen writes many bookings of a parking at once, so it first takes the lock of every parking
// involved (see activate): a confirm at the same moment would otherwise deadlock with it. The locks are
// taken in one order, so two of these can't block each other either.
func (r *BookingRepository) cancelOpen(
	ctx context.Context, op, which string, id uuid.UUID, reason entity.CallOffReason, now time.Time,
) ([]*aggregate.Booking, error) {
	lock := "select pg_advisory_xact_lock($3::int4, key) from (select distinct hashtext(parking_id::text) as key " +
		"from bookings where " + openBookings + which + " order by key) parkings"
	update := "update bookings set status = 'cancelled', called_off_reason = $3::booking_call_off_reason, " +
		"call_off_event_pending = true where " + openBookings + which + " returning " + strings.Join(bookingColumns(), ", ")

	var cancelled []*aggregate.Booking

	err := r.db.InTx(ctx, postgres.ReadCommitted, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, lock, id, now, confirmLockClass); err != nil {
			return translate("lock the parkings' confirms", err)
		}

		var err error
		if cancelled, err = queryBookings(ctx, tx, "cancel", update, []any{id, now, string(reason)}); err != nil {
			return translate("cancel the open bookings", err)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return cancelled, nil
}

// DeleteByUser soft-deletes every booking the user made, and returns them.
func (r *BookingRepository) DeleteByUser(ctx context.Context, userID entity.UserID) ([]*aggregate.Booking, error) {
	const op = "postgres.(BookingRepository).DeleteByUser"

	query, args, err := r.db.Builder.
		Update(bookingTable).
		Set(deletedAtColumn, time.Now()).
		Where(sq.Eq{userIDColumn: userID.UUID(), deletedAtColumn: nil}).
		Suffix("RETURNING " + strings.Join(bookingColumns(), ", ")).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	return queryBookings(ctx, r.db, op, query, args)
}

// GetUnfinishedCallOffs returns the bookings that were cancelled or rejected at or before calledOffBefore
// and still have a paid payment or an event to publish, oldest first. Deleted bookings are included:
// their driver is owed the money all the same.
func (r *BookingRepository) GetUnfinishedCallOffs(
	ctx context.Context, calledOffBefore time.Time,
) ([]*aggregate.Booking, error) {
	const op = "postgres.(BookingRepository).GetUnfinishedCallOffs"

	query, args, err := r.db.Builder.
		Select(bookingColumns()...).
		From(bookingTable).
		Where(sq.Eq{statusColumn: []string{string(entity.BookingStatusCancelled), string(entity.BookingStatusRejected)}}).
		Where(sq.LtOrEq{updatedAtColumn: calledOffBefore}).
		Where("("+callOffEventPendingColumn+" OR EXISTS (SELECT 1 FROM "+paymentTable+" p WHERE p."+bookingIDColumn+
			" = "+bookingTable+"."+idColumn+" AND p."+statusColumn+" = ?))", string(entity.PaymentStatusPaid)).
		OrderBy(updatedAtColumn, idColumn).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	return queryBookings(ctx, r.db, op, query, args)
}
