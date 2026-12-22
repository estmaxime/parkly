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

// ChangeStatus moves a booking from status `from` to status `to`. The update only applies while the
// booking still has status `from` (compare-and-set), so a request that read the booking before a
// concurrent change can't overwrite that change: it gets ErrBookingStatusChanged instead.
// ErrBookingSlotTaken means `to` is active and another active booking holds the slot.
//
// Confirming (to = active) fires trigger_reject_overlapping_bookings, which rejects the overlapping
// pending bookings of the same parking. Two overlapping confirms running at once would each lock
// their own booking and then wait for the other's, a deadlock Postgres breaks by aborting one
// (40P01). So a confirm first takes a per-parking advisory lock (see confirm): the second confirm
// waits for the first to commit, then finds its booking already rejected and gets
// ErrBookingStatusChanged. A writer that changes several bookings of a parking must take the same
// lock first, as UserRepository.DeleteCascade does; ErrDeadlockDetected is left for one that doesn't.
func (r *BookingRepository) ChangeStatus(ctx context.Context, bookingID entity.BookingID, from, to entity.BookingStatus) error {
	const op = "postgres.(BookingRepository).ChangeStatus"
	query, args, err := r.db.Builder.
		Update(bookingTable).
		Set(statusColumn, to).
		Set(updatedAtColumn, time.Now()).
		Where(sq.And{
			sq.Eq{idColumn: bookingID.UUID()},
			sq.Eq{statusColumn: from},
			sq.Expr(deletedAtColumn + " IS NULL"),
		}).
		ToSql()

	if err != nil {
		return fmt.Errorf("%s: failed to init query: %w", op, err)
	}

	if to == entity.BookingStatusActive {
		return r.confirm(ctx, op, bookingID, query, args)
	}

	tag, err := r.db.Exec(ctx, query, args...)

	return changeStatusResult(op, tag, err)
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

// GetPendingOverlappingBookings returns all pending bookings for parkingID whose
// time window overlaps [start, end), excluding excludeID. Used to pre-compute
// which bookings the DB trigger will reject when a booking is confirmed.
func (r *BookingRepository) GetPendingOverlappingBookings(ctx context.Context, parkingID entity.ParkingID, start, end time.Time, excludeID entity.BookingID) ([]*aggregate.Booking, error) {
	const op = "postgres.(BookingRepository).GetPendingOverlappingBookings"

	query, args, err := r.db.Builder.
		Select(idColumn, parkingIDColumn, userIDColumn,
			statusColumn, startTimeColumn, endTimeColumn,
			totalPriceColumn, createdAtColumn, updatedAtColumn).
		From(bookingTable).
		Where(sq.And{
			sq.Eq{parkingIDColumn: parkingID.UUID()},
			sq.Eq{statusColumn: string(entity.BookingStatusPending)},
			sq.NotEq{idColumn: excludeID.UUID()},
			sq.Expr(deletedAtColumn + " IS NULL"),
			sq.Expr(startTimeColumn+" < ? AND "+endTimeColumn+" > ?", end, start),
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

	bookings, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*aggregate.Booking, error) {
		var d dto.BookingDTO

		scanErr := row.Scan(&d.ID, &d.ParkingID, &d.UserID,
			&d.Status, &d.StartTime, &d.EndTime,
			&d.TotalPrice, &d.CreatedAt, &d.UpdatedAt)
		if scanErr != nil {
			return nil, fmt.Errorf("scan: %w", scanErr)
		}

		return d.ToEntity()
	})
	if err != nil {
		return nil, fmt.Errorf("%s: collect: %w", op, err)
	}

	return bookings, nil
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

// confirm runs the pending -> active update in a transaction whose first statement takes the
// advisory lock of the booking's parking. The lock is taken before any row is locked, so every
// confirm of a parking acquires its locks in the same order and none of them can deadlock with
// another. The lock is released when the transaction ends; it is transaction-level on purpose,
// because a session-level lock would stay held by a pooled connection if an unlock were missed.
// The wait is bounded by ctx and by the other confirm, which holds the lock for one short update.
func (r *BookingRepository) confirm(
	ctx context.Context, op string, bookingID entity.BookingID, update string, updateArgs []any,
) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%s: begin tx: %w", op, err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	// A plain SELECT takes no row lock, and parking_id never changes, so reading it here is safe.
	if _, err = tx.Exec(ctx, confirmLockQuery, confirmLockClass, bookingID.UUID()); err != nil {
		return fmt.Errorf("%s: lock the parking's confirms: %w", op, err)
	}

	tag, err := tx.Exec(ctx, update, updateArgs...)
	if statusErr := changeStatusResult(op, tag, err); statusErr != nil {
		return statusErr
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: commit: %w", op, err)
	}

	return nil
}
