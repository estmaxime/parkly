package postgres

import (
	"context"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	application "github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/domain/aggregate"
	"github.com/estmaxime/parkly/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/internal/infrastructure/repository/errs"
	"github.com/estmaxime/parkly/internal/infrastructure/repository/postgres/dto"
	"github.com/estmaxime/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type BookingRepository struct {
	db *postgres.DB
}

func NewBookingRepository(db *postgres.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) Create(ctx context.Context, booking *aggregate.Booking) (uuid.UUID, error) {
	const op = "postgres.(BookingRepository).Create"
	bookingDTO := dto.FromBookingEntity(booking)
	query, args, err := r.db.Builder.
		Insert(bookingTable).
		Columns(idColumn, parkingIDColumn, userIDColumn,
			statusColumn, startTimeColumn, endTimeColumn,
			totalPriceColumn, createdAtColumn, updatedAtColumn).
		Values(bookingDTO.ID, bookingDTO.ParkingID, bookingDTO.UserID,
			bookingDTO.Status, bookingDTO.StartTime, bookingDTO.EndTime,
			bookingDTO.TotalPrice, bookingDTO.CreatedAt, bookingDTO.UpdatedAt).
		Suffix("RETURNING id").
		ToSql()

	if err != nil {
		return uuid.Nil, fmt.Errorf("%s: failed to init query: %w", op, err)
	}

	var id uuid.UUID
	row := r.db.QueryRow(ctx, query, args...)
	err = row.Scan(&id)
	if err != nil {
		if translated := repoerrs.TranslatePG(err); translated != err {
			return uuid.Nil, translated
		}
		return uuid.Nil, fmt.Errorf("%s: failed to execute query: %w", op, err)
	}

	return id, nil
}

func (r *BookingRepository) GetByID(ctx context.Context, bookingID entity.BookingID) (*aggregate.Booking, error) {
	const op = "postgres.(BookingRepository).GetByID"
	var bookingDTO dto.BookingDTO
	query, args, err := r.db.Builder.
		Select(idColumn, parkingIDColumn, userIDColumn,
			statusColumn, startTimeColumn, endTimeColumn,
			totalPriceColumn, createdAtColumn, updatedAtColumn).
		From(bookingTable).
		Where(sq.And{sq.Eq{idColumn: bookingID.UUID()}, sq.Expr(deletedAtColumn + " IS NULL")}).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("%s: failed to init query: %w", op, err)
	}

	err = r.db.QueryRow(ctx, query, args...).Scan(&bookingDTO.ID, &bookingDTO.ParkingID, &bookingDTO.UserID,
		&bookingDTO.Status, &bookingDTO.StartTime, &bookingDTO.EndTime,
		&bookingDTO.TotalPrice, &bookingDTO.CreatedAt, &bookingDTO.UpdatedAt)
	if err != nil {
		if postgres.NoRowsFound(err) {
			return nil, repoerrs.ErrBookingNotFound
		}
		return nil, fmt.Errorf("%s: failed to execute query: %w", op, err)
	}

	booking, err := bookingDTO.ToEntity()
	if err != nil {
		return nil, fmt.Errorf("%s: failed to convert to entity: %w", op, err)
	}
	return booking, nil
}

func (r *BookingRepository) GetByUserID(ctx context.Context, userID entity.UserID, limit, offset uint64) ([]*aggregate.Booking, error) {
	filter := &application.BookingFilter{UserID: &userID}
	return r.GetAll(ctx, filter, limit, offset)
}

func (r *BookingRepository) GetByParkingID(ctx context.Context, parkingID entity.ParkingID, limit, offset uint64) ([]*aggregate.Booking, error) {
	filter := &application.BookingFilter{ParkingID: &parkingID}
	return r.GetAll(ctx, filter, limit, offset)
}

func (r *BookingRepository) GetAll(ctx context.Context, filter *application.BookingFilter, limit, offset uint64) ([]*aggregate.Booking, error) {
	const op = "postgres.(BookingRepository).GetAll"

	where := buildBookingSQLFilter(filter)
	where = append(where, sq.Expr(deletedAtColumn+" IS NULL"))
	builder := r.db.Builder.
		Select(idColumn, parkingIDColumn, userIDColumn,
			statusColumn, startTimeColumn, endTimeColumn,
			totalPriceColumn, createdAtColumn, updatedAtColumn).
		From(bookingTable).
		OrderBy(createdAtColumn + " desc").
		Where(where)

	if limit > 0 {
		builder = builder.Limit(limit)
	}
	if offset > 0 {
		builder = builder.Offset(offset)
	}

	query, args, err := builder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: failed to init query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to execute query: %w", op, err)
	}
	defer rows.Close()

	bookings := make([]*aggregate.Booking, 0)
	for rows.Next() {
		var bookingDTO dto.BookingDTO
		err = rows.Scan(&bookingDTO.ID, &bookingDTO.ParkingID, &bookingDTO.UserID,
			&bookingDTO.Status, &bookingDTO.StartTime, &bookingDTO.EndTime,
			&bookingDTO.TotalPrice, &bookingDTO.CreatedAt, &bookingDTO.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("%s: scan: %w", op, err)
		}

		booking, toEntityErr := bookingDTO.ToEntity()
		if toEntityErr != nil {
			return nil, fmt.Errorf("%s: failed to convert to entity: %w", op, toEntityErr)
		}
		bookings = append(bookings, booking)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate result rows: %w", op, err)
	}

	return bookings, nil
}

func (r *BookingRepository) Delete(ctx context.Context, bookingID entity.BookingID) error {
	const op = "postgres.(BookingRepository).Delete"
	query, args, err := r.db.Builder.
		Update(bookingTable).
		Set(deletedAtColumn, time.Now()).
		Set(updatedAtColumn, time.Now()).
		Where(sq.And{sq.Eq{idColumn: bookingID.UUID()}, sq.Expr(deletedAtColumn + " IS NULL")}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: failed to init query: %w", op, err)
	}

	tag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: failed to execute query: %w", op, err)
	}
	if tag.RowsAffected() == 0 {
		return repoerrs.ErrBookingNotFound
	}
	return nil
}

// confirmLockClass is the first key of the advisory lock that serializes the confirms of one parking,
// and any other write to several of its bookings at once:
// pg_advisory_xact_lock(confirmLockClass, hashtext(parking_id::text)). Any other advisory lock taken
// in this database must use a different first key, so the two never block each other.
const confirmLockClass int32 = 1

// confirmLockQuery takes the confirm lock of the booking's parking ($1 = confirmLockClass, $2 = booking id).
const confirmLockQuery = "SELECT pg_advisory_xact_lock($1, hashtext(" + parkingIDColumn + "::text)) FROM " +
	bookingTable + " WHERE " + idColumn + " = $2"

// rejectedByConfirmSQL matches the bookings that trigger_reject_overlapping_bookings rejected in the
// running transaction, after it confirmed the booking ?. A row's xmin is the transaction that wrote its
// current version, so a booking rejected earlier, or by anyone else, never matches.
const rejectedByConfirmSQL = parkingIDColumn + " = (SELECT " + parkingIDColumn + " FROM " + bookingTable +
	" WHERE " + idColumn + " = ?) AND " + statusColumn + " = 'rejected' AND " + deletedAtColumn + " IS NULL" +
	" AND xmin = pg_current_xact_id()::xid"

// ChangeStatus moves a booking from status `from` to status `to`. The update only applies while the
// booking still has status `from` (compare-and-set), so a request that read the booking before a
// concurrent change can't overwrite that change: it gets ErrBookingStatusChanged instead.
// ErrBookingSlotTaken means `to` is active and another active booking holds the slot.
//
// Use Confirm to confirm a pending booking: that also rejects other bookings, which must be refunded.
// Becoming active in any other way (a cancel that is undone) takes the same lock as a confirm.
func (r *BookingRepository) ChangeStatus(ctx context.Context, bookingID entity.BookingID, from, to entity.BookingStatus) error {
	const op = "postgres.(BookingRepository).ChangeStatus"

	if to == entity.BookingStatusActive {
		_, err := r.activate(ctx, op, bookingID, from)

		return err
	}

	query, args, err := r.changeStatus(bookingID, from, to).ToSql()
	if err != nil {
		return fmt.Errorf("%s: failed to init query: %w", op, err)
	}

	tag, err := r.db.Exec(ctx, query, args...)

	return changeStatusResult(op, tag, err)
}

// Confirm moves a booking from pending to active and returns the bookings that were rejected with it.
// It fails like ChangeStatus.
//
// Confirming fires trigger_reject_overlapping_bookings, which rejects the overlapping pending bookings
// of the same parking. They are read back in the same transaction, so the list is exactly what the
// trigger rejected, including a booking made a moment before. If they can't be read, nothing is confirmed.
//
// Two overlapping confirms running at once would each lock their own booking and then wait for the
// other's, a deadlock Postgres breaks by aborting one (40P01). So a confirm first takes a per-parking
// advisory lock (see activate): the second confirm waits for the first to commit, then finds its booking
// already rejected and gets ErrBookingStatusChanged. A writer that changes several bookings of a parking
// must take the same lock first, as UserRepository.DeleteCascade does; ErrDeadlockDetected is left for
// one that doesn't.
func (r *BookingRepository) Confirm(ctx context.Context, bookingID entity.BookingID) ([]*aggregate.Booking, error) {
	return r.activate(ctx, "postgres.(BookingRepository).Confirm", bookingID, entity.BookingStatusPending)
}

// changeStatusResult turns the outcome of a ChangeStatus update into the repository's errors.
func changeStatusResult(op string, tag pgconn.CommandTag, err error) error {
	if err != nil {
		if translated := repoerrs.TranslatePG(err); translated != err {
			return fmt.Errorf("%s: %w", op, translated)
		}

		return fmt.Errorf("%s: failed to execute query: %w", op, err)
	}

	if tag.RowsAffected() == 0 {
		return repoerrs.ErrBookingStatusChanged
	}

	return nil
}

// GetRefundOwed returns the bookings that were cancelled or rejected at or before calledOffBefore and
// still have a paid payment, oldest first. Deleted bookings are included: their driver is owed the
// money all the same.
func (r *BookingRepository) GetRefundOwed(ctx context.Context, calledOffBefore time.Time) ([]*aggregate.Booking, error) {
	const op = "postgres.(BookingRepository).GetRefundOwed"

	query, args, err := r.db.Builder.
		Select(idColumn, parkingIDColumn, userIDColumn,
			statusColumn, startTimeColumn, endTimeColumn,
			totalPriceColumn, createdAtColumn, updatedAtColumn).
		From(bookingTable).
		Where(sq.And{
			sq.Eq{statusColumn: []string{string(entity.BookingStatusCancelled), string(entity.BookingStatusRejected)}},
			sq.LtOrEq{updatedAtColumn: calledOffBefore},
			sq.Expr("EXISTS (SELECT 1 FROM parking_sessions p WHERE p.booking_id = "+bookingTable+"."+idColumn+
				" AND p.status = ?)", string(entity.PaymentStatusPaid)),
		}).
		OrderBy(updatedAtColumn, idColumn).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: query: %w", op, err)
	}

	bookings, err := pgx.CollectRows(rows, scanBooking)
	if err != nil {
		return nil, fmt.Errorf("%s: collect: %w", op, err)
	}

	return bookings, nil
}

// GetBookedParkingIDsInRange returns IDs of parkings that have at least one
// confirmed (active) booking overlapping [start, end). Pending bookings do not
// occupy a slot until the owner confirms one.
func (r *BookingRepository) GetBookedParkingIDsInRange(ctx context.Context, start, end time.Time) ([]uuid.UUID, error) {
	const op = "postgres.(BookingRepository).GetBookedParkingIDsInRange"

	query, args, err := r.db.Builder.
		Select("DISTINCT " + parkingIDColumn).
		From(bookingTable).
		Where(sq.Expr(deletedAtColumn + " IS NULL")).
		Where(sq.Eq{statusColumn: string(entity.BookingStatusActive)}).
		Where(sq.Expr(startTimeColumn+" < ? AND "+endTimeColumn+" > ?", end, start)).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: query: %w", op, err)
	}
	defer rows.Close()

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err = rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("%s: scan: %w", op, err)
		}
		ids = append(ids, id)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate: %w", op, err)
	}
	return ids, nil
}

// GetActiveEndedBefore returns active bookings whose end_time is at or before cutoff.
// Used by the booking reminder job to find sessions that have already ended.
func (r *BookingRepository) GetActiveEndedBefore(ctx context.Context, cutoff time.Time) ([]*aggregate.Booking, error) {
	const op = "postgres.(BookingRepository).GetActiveEndedBefore"

	query, args, err := r.db.Builder.
		Select(idColumn, parkingIDColumn, userIDColumn,
			statusColumn, startTimeColumn, endTimeColumn,
			totalPriceColumn, createdAtColumn, updatedAtColumn).
		From(bookingTable).
		Where(sq.And{
			sq.Eq{statusColumn: string(entity.BookingStatusActive)},
			sq.Expr(deletedAtColumn + " IS NULL"),
			sq.Expr(endTimeColumn+" <= ?", cutoff),
		}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: query: %w", op, err)
	}
	defer rows.Close()

	var bookings []*aggregate.Booking
	for rows.Next() {
		var d dto.BookingDTO
		if err = rows.Scan(&d.ID, &d.ParkingID, &d.UserID,
			&d.Status, &d.StartTime, &d.EndTime,
			&d.TotalPrice, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, fmt.Errorf("%s: scan: %w", op, err)
		}
		b, toErr := d.ToEntity()
		if toErr != nil {
			return nil, fmt.Errorf("%s: to entity: %w", op, toErr)
		}
		bookings = append(bookings, b)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate: %w", op, err)
	}
	return bookings, nil
}

// accountBookingsSQL matches the bookings that go with an account: the ones the user made and the ones
// on any listing they own, including a listing deleted earlier. Both placeholders are the user id.
const accountBookingsSQL = "(" + userIDColumn + " = ? OR " + parkingIDColumn +
	" IN (SELECT " + idColumn + " FROM " + parkingTable + " WHERE owner_id = ?))"

// openAccountBookings matches the account's bookings that have to be cancelled, and refunded if paid,
// before the account can be deleted: pending or active ones that are not over at `now`.
func openAccountBookings(userID entity.UserID, now time.Time) sq.And {
	return sq.And{
		sq.Expr(accountBookingsSQL, userID.UUID(), userID.UUID()),
		sq.Eq{statusColumn: []string{string(entity.BookingStatusPending), string(entity.BookingStatusActive)}},
		sq.Expr(endTimeColumn+" > ?", now),
		sq.Expr(deletedAtColumn + " IS NULL"),
	}
}

// GetOpenByAccount returns the open bookings that go with an account (see openAccountBookings).
func (r *BookingRepository) GetOpenByAccount(
	ctx context.Context, userID entity.UserID, now time.Time,
) ([]*aggregate.Booking, error) {
	const op = "postgres.(BookingRepository).GetOpenByAccount"

	query, args, err := r.db.Builder.
		Select(idColumn, parkingIDColumn, userIDColumn,
			statusColumn, startTimeColumn, endTimeColumn,
			totalPriceColumn, createdAtColumn, updatedAtColumn).
		From(bookingTable).
		Where(openAccountBookings(userID, now)).
		OrderBy(startTimeColumn, idColumn).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: query: %w", op, err)
	}

	bookings, err := pgx.CollectRows(rows, scanBooking)
	if err != nil {
		return nil, fmt.Errorf("%s: collect: %w", op, err)
	}

	return bookings, nil
}

// scanBooking reads a booking from a row of id, parking_id, user_id, status, start_time, end_time,
// total_price, created_at and updated_at.
func scanBooking(row pgx.CollectableRow) (*aggregate.Booking, error) {
	var d dto.BookingDTO

	err := row.Scan(&d.ID, &d.ParkingID, &d.UserID,
		&d.Status, &d.StartTime, &d.EndTime,
		&d.TotalPrice, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("scan: %w", err)
	}

	return d.ToEntity()
}

func buildBookingSQLFilter(f *application.BookingFilter) sq.And {
	where := sq.And{}
	if f == nil {
		return where
	}
	if f.Status != nil {
		where = append(where, sq.Eq{statusColumn: *f.Status})
	}
	if f.StartTime != nil {
		where = append(where, sq.GtOrEq{startTimeColumn: *f.StartTime})
	}
	if f.EndTime != nil {
		where = append(where, sq.LtOrEq{endTimeColumn: *f.EndTime})
	}
	if f.UserID != nil {
		where = append(where, sq.Eq{userIDColumn: f.UserID.UUID()})
	}
	if f.ParkingID != nil {
		where = append(where, sq.Eq{parkingIDColumn: f.ParkingID.UUID()})
	}
	return where
}

// changeStatus is the compare-and-set update of ChangeStatus.
func (r *BookingRepository) changeStatus(bookingID entity.BookingID, from, to entity.BookingStatus) sq.UpdateBuilder {
	return r.db.Builder.
		Update(bookingTable).
		Set(statusColumn, to).
		Set(updatedAtColumn, time.Now()).
		Where(sq.And{
			sq.Eq{idColumn: bookingID.UUID()},
			sq.Eq{statusColumn: from},
			sq.Expr(deletedAtColumn + " IS NULL"),
		})
}

// activate makes a booking active in a transaction whose first statement takes the advisory lock of the
// booking's parking, and returns the bookings the confirm trigger rejected in it (none unless the booking
// was pending). The lock is taken before any row is locked, so every confirm of a parking acquires its
// locks in the same order and none of them can deadlock with another. The lock is released when the
// transaction ends; it is transaction-level on purpose, because a session-level lock would stay held by a
// pooled connection if an unlock were missed. The wait is bounded by ctx and by the other confirm, which
// holds the lock for one short update.
func (r *BookingRepository) activate(
	ctx context.Context, op string, bookingID entity.BookingID, from entity.BookingStatus,
) ([]*aggregate.Booking, error) {
	update, updateArgs, err := r.changeStatus(bookingID, from, entity.BookingStatusActive).ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build update: %w", op, err)
	}

	query, args, err := r.db.Builder.
		Select(idColumn, parkingIDColumn, userIDColumn,
			statusColumn, startTimeColumn, endTimeColumn,
			totalPriceColumn, createdAtColumn, updatedAtColumn).
		From(bookingTable).
		Where(sq.Expr(rejectedByConfirmSQL, bookingID.UUID())).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build rejected bookings query: %w", op, err)
	}

	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: begin tx: %w", op, err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	// A plain SELECT takes no row lock, and parking_id never changes, so reading it here is safe.
	if _, err = tx.Exec(ctx, confirmLockQuery, confirmLockClass, bookingID.UUID()); err != nil {
		return nil, fmt.Errorf("%s: lock the parking's confirms: %w", op, err)
	}

	tag, err := tx.Exec(ctx, update, updateArgs...)
	if statusErr := changeStatusResult(op, tag, err); statusErr != nil {
		return nil, statusErr
	}

	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: query the rejected bookings: %w", op, err)
	}

	rejected, err := pgx.CollectRows(rows, scanBooking)
	if err != nil {
		return nil, fmt.Errorf("%s: collect the rejected bookings: %w", op, err)
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("%s: commit: %w", op, err)
	}

	return rejected, nil
}
