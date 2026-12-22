package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	sq "github.com/Masterminds/squirrel"

	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/booking-payment/internal/domain/entity"
	repoerrs "github.com/estmaxime/parkly/services/booking-payment/internal/repository/errs"
	"github.com/estmaxime/parkly/services/booking-payment/internal/repository/postgres/dto"
	"github.com/estmaxime/parkly/services/booking-payment/internal/service"
	servicedto "github.com/estmaxime/parkly/services/booking-payment/internal/service/dto"
)

// insertBookingQuery stores a booking unless an active booking of the same
// listing overlaps it. Pending bookings may overlap each other: the owner
// confirms one and trigger_reject_overlapping_bookings rejects the rest.
const insertBookingQuery = `
insert into bookings (id, parking_id, user_id, owner_id, status, start_time, end_time, amount_cents, currency,
                      parking_title, parking_address, latitude, longitude, created_at, updated_at)
select $1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::booking_status, $6::timestamptz, $7::timestamptz, $8::bigint,
       $9::char(3), $10::varchar, $11::text, $12::float8, $13::float8, $14::timestamptz, $15::timestamptz
where not exists (
    select 1
      from bookings
     where parking_id = $2::uuid
       and status = 'active'
       and deleted_at is null
       and tstzrange(start_time, end_time, '[)') && tstzrange($6::timestamptz, $7::timestamptz, '[)'))
returning id`

// confirmLockClass is the first key of the advisory lock that serializes the confirms of one parking:
// pg_advisory_xact_lock(confirmLockClass, hashtext(parking_id::text)). Any other advisory lock taken
// in this database must use a different first key, so the two never block each other.
const confirmLockClass int32 = 1

// confirmLockQuery takes the advisory lock of a booking's parking ($1 confirmLockClass, $2 the booking ID).
const confirmLockQuery = `select pg_advisory_xact_lock($1::int4, hashtext(parking_id::text)) from bookings where id = $2::uuid`

// rejectedByConfirm matches the bookings that trigger_reject_overlapping_bookings rejected in the running
// transaction, after it confirmed the booking ?. A row's xmin is the transaction that wrote its current
// version, so a booking rejected earlier, or by anyone else, never matches.
const rejectedByConfirm = "parking_id = (select parking_id from bookings where id = ?) " +
	"and status = 'rejected' and deleted_at is null and xmin = pg_current_xact_id()::xid"

var (
	_ service.BookingRepository       = (*BookingRepository)(nil)
	_ service.UnfinishedCallOffReader = (*BookingRepository)(nil)
	_ service.ActiveBookingRepository = (*BookingRepository)(nil)
	_ service.PaymentBookingReader    = (*BookingRepository)(nil)
	_ service.EndedBookingRepository  = (*BookingRepository)(nil)
)

// BookingRepository stores bookings in Postgres.
type BookingRepository struct {
	db *postgres.DB
}

// NewBookingRepository returns a BookingRepository on db.
func NewBookingRepository(db *postgres.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

// Create stores a new booking and returns its ID. It returns ErrBookingSlotTaken
// when an active booking of the listing overlaps it.
func (r *BookingRepository) Create(ctx context.Context, booking *aggregate.Booking) (uuid.UUID, error) {
	const op = "postgres.(BookingRepository).Create"

	d := dto.FromBookingEntity(booking)

	var id uuid.UUID

	err := r.db.QueryRow(ctx, insertBookingQuery,
		d.ID, d.ParkingID, d.UserID, d.OwnerID, d.Status, d.StartTime, d.EndTime, d.AmountCents, d.Currency,
		d.ParkingTitle, d.ParkingAddress, d.Latitude, d.Longitude, d.CreatedAt, d.UpdatedAt,
	).Scan(&id)
	if err != nil {
		if postgres.NoRowsFound(err) {
			return uuid.Nil, repoerrs.ErrBookingSlotTaken
		}

		return uuid.Nil, translate(op, err)
	}

	return id, nil
}

// GetByID returns a booking that isn't deleted.
func (r *BookingRepository) GetByID(ctx context.Context, bookingID entity.BookingID) (*aggregate.Booking, error) {
	const op = "postgres.(BookingRepository).GetByID"

	query, args, err := r.db.Builder.
		Select(bookingColumns()...).
		From(bookingTable).
		Where(sq.Eq{idColumn: bookingID.UUID(), deletedAtColumn: nil}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var d dto.BookingDTO
	if err = r.db.QueryRow(ctx, query, args...).Scan(d.ScanDest()...); err != nil {
		if postgres.NoRowsFound(err) {
			return nil, repoerrs.ErrBookingNotFound
		}

		return nil, fmt.Errorf("%s: query: %w", op, err)
	}

	return d.ToEntity(), nil
}

// GetByUserID lists a user's bookings, by start time, newest first.
func (r *BookingRepository) GetByUserID(
	ctx context.Context, userID entity.UserID, page servicedto.Page,
) ([]*aggregate.Booking, error) {
	return r.GetAll(ctx, servicedto.BookingFilter{Status: nil, UserID: &userID, ParkingID: nil}, page)
}

// GetByParkingID lists a listing's bookings, by start time, newest first.
func (r *BookingRepository) GetByParkingID(
	ctx context.Context, parkingID entity.ParkingID, page servicedto.Page,
) ([]*aggregate.Booking, error) {
	return r.GetAll(ctx, servicedto.BookingFilter{Status: nil, UserID: nil, ParkingID: &parkingID}, page)
}

// GetAll lists the bookings that match filter, by start time, newest first.
func (r *BookingRepository) GetAll(
	ctx context.Context, filter servicedto.BookingFilter, page servicedto.Page,
) ([]*aggregate.Booking, error) {
	const op = "postgres.(BookingRepository).GetAll"

	where := sq.Eq{deletedAtColumn: nil}
	if filter.Status != nil {
		where[statusColumn] = string(*filter.Status)
	}

	if filter.UserID != nil {
		where[userIDColumn] = filter.UserID.UUID()
	}

	if filter.ParkingID != nil {
		where[parkingIDColumn] = filter.ParkingID.UUID()
	}

	builder := r.db.Builder.
		Select(bookingColumns()...).
		From(bookingTable).
		Where(where).
		OrderBy(startTimeColumn+" DESC", idColumn+" DESC")

	if page.Limit > 0 {
		builder = builder.Limit(page.Limit)
	}

	if page.Offset > 0 {
		builder = builder.Offset(page.Offset)
	}

	query, args, err := builder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	return queryBookings(ctx, r.db, op, query, args)
}

// DeleteUnpaid soft-deletes a booking that has no paid payment. It returns
// ErrBookingPaid for a booking with one, and ErrBookingNotFound for a booking
// that doesn't exist or is deleted already. The check and the delete are one
// statement, so a payment can't be recorded as paid in between.
func (r *BookingRepository) DeleteUnpaid(ctx context.Context, bookingID entity.BookingID) error {
	const op = "postgres.(BookingRepository).DeleteUnpaid"

	now := time.Now()

	query, args, err := r.db.Builder.
		Update(bookingTable).
		Set(deletedAtColumn, now).
		Set(updatedAtColumn, now).
		Where(sq.Eq{idColumn: bookingID.UUID(), deletedAtColumn: nil}).
		Where("NOT EXISTS (SELECT 1 FROM "+paymentTable+" WHERE "+bookingIDColumn+" = ? AND "+statusColumn+" = ?)",
			bookingID.UUID(), string(entity.PaymentStatusPaid)).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	tag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return translate(op, err)
	}

	if tag.RowsAffected() > 0 {
		return nil
	}

	// Nothing was deleted: tell a paid booking from a missing one.
	if _, err = r.GetByID(ctx, bookingID); err != nil {
		return err
	}

	return repoerrs.ErrBookingPaid
}

// CountByParking counts a listing's bookings, cancelled and deleted ones left out.
func (r *BookingRepository) CountByParking(ctx context.Context, parkingID entity.ParkingID) (int, error) {
	const op = "postgres.(BookingRepository).CountByParking"

	query, args, err := r.db.Builder.
		Select("COUNT(*)").
		From(bookingTable).
		Where(sq.Eq{parkingIDColumn: parkingID.UUID(), deletedAtColumn: nil}).
		Where(sq.NotEq{statusColumn: string(entity.BookingStatusCancelled)}).
		ToSql()
	if err != nil {
		return 0, fmt.Errorf("%s: build query: %w", op, err)
	}

	var total int
	if err = r.db.QueryRow(ctx, query, args...).Scan(&total); err != nil {
		return 0, fmt.Errorf("%s: query: %w", op, err)
	}

	return total, nil
}

// ChangeStatus moves a booking from status `from` to status `to`. The update only applies while the
// booking still has status `from` (compare-and-set), so a request that read the booking before a
// concurrent change can't overwrite that change: it gets ErrBookingStatusChanged instead.
//
// Use Confirm to confirm a booking, and the methods in call_off.go to cancel or reject one.
func (r *BookingRepository) ChangeStatus(ctx context.Context, bookingID entity.BookingID, from, to entity.BookingStatus) error {
	const op = "postgres.(BookingRepository).ChangeStatus"

	query, args, err := r.changeStatus(bookingID, from, to).ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	tag, err := r.db.Exec(ctx, query, args...)

	return changeStatusResult(op, tag, err)
}

// Confirm moves a booking from pending to active and returns the bookings that were rejected with it.
// It fails like ChangeStatus, or with ErrBookingSlotTaken when another active booking holds the slot.
//
// Confirming fires trigger_reject_overlapping_bookings, which rejects the overlapping pending bookings
// of the same parking. They are read back in the same transaction, so the list is exactly what the
// trigger rejected, including a booking made a moment before. If they can't be read, nothing is confirmed.
//
// Two overlapping confirms running at once would each lock their own booking and then wait for the
// other's, a deadlock Postgres breaks by aborting one (40P01). So a confirm first takes a per-parking
// advisory lock (see activate): the second confirm waits for the first to commit, then finds its booking
// already rejected and gets ErrBookingStatusChanged. ErrDeadlockDetected can still come from writers
// that don't take that lock. In a transaction of the caller, Confirm must therefore come first.
func (r *BookingRepository) Confirm(ctx context.Context, bookingID entity.BookingID) ([]*aggregate.Booking, error) {
	const op = "postgres.(BookingRepository).Confirm"

	update, updateArgs, err := r.changeStatus(bookingID, entity.BookingStatusPending, entity.BookingStatusActive).ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build update: %w", op, err)
	}

	query, args, err := r.db.Builder.
		Select(bookingColumns()...).
		From(bookingTable).
		Where(rejectedByConfirm, bookingID.UUID()).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var rejected []*aggregate.Booking

	err = r.db.InTx(ctx, postgres.ReadCommitted, func(tx pgx.Tx) error {
		if txErr := activate(ctx, tx, bookingID, update, updateArgs); txErr != nil {
			return txErr
		}

		var txErr error

		rejected, txErr = queryBookings(ctx, tx, "read the rejected bookings", query, args)

		return txErr
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return rejected, nil
}

// GetBookedParkingIDsInRange returns the IDs of the listings that have at least one active booking
// overlapping [start, end). Pending bookings don't hold a slot until the owner confirms one.
func (r *BookingRepository) GetBookedParkingIDsInRange(ctx context.Context, start, end time.Time) ([]uuid.UUID, error) {
	const op = "postgres.(BookingRepository).GetBookedParkingIDsInRange"

	query, args, err := r.db.Builder.
		Select("DISTINCT " + parkingIDColumn).
		From(bookingTable).
		Where(sq.Eq{statusColumn: string(entity.BookingStatusActive), deletedAtColumn: nil}).
		Where(sq.Expr(startTimeColumn+" < ? AND "+endTimeColumn+" > ?", end, start)).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: query: %w", op, err)
	}

	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, fmt.Errorf("%s: scan: %w", op, err)
	}

	return ids, nil
}

// HasActiveBooking reports whether the user has an active booking of the listing.
func (r *BookingRepository) HasActiveBooking(
	ctx context.Context, userID entity.UserID, parkingID entity.ParkingID,
) (bool, error) {
	const op = "postgres.(BookingRepository).HasActiveBooking"

	query, args, err := r.db.Builder.
		Select("1").
		Prefix("SELECT EXISTS (").
		From(bookingTable).
		Where(sq.Eq{
			userIDColumn:    userID.UUID(),
			parkingIDColumn: parkingID.UUID(),
			statusColumn:    string(entity.BookingStatusActive),
			deletedAtColumn: nil,
		}).
		Suffix(")").
		ToSql()
	if err != nil {
		return false, fmt.Errorf("%s: build query: %w", op, err)
	}

	var active bool
	if err := r.db.QueryRow(ctx, query, args...).Scan(&active); err != nil {
		return false, fmt.Errorf("%s: query: %w", op, err)
	}

	return active, nil
}

// GetReviewDue returns the active bookings that ended at or before cutoff and whose driver wasn't asked
// for a review yet.
func (r *BookingRepository) GetReviewDue(ctx context.Context, cutoff time.Time) ([]*aggregate.Booking, error) {
	const op = "postgres.(BookingRepository).GetReviewDue"

	query, args, err := r.db.Builder.
		Select(bookingColumns()...).
		From(bookingTable).
		Where(sq.Eq{statusColumn: string(entity.BookingStatusActive), deletedAtColumn: nil, reviewRemindedAtColumn: nil}).
		Where(sq.LtOrEq{endTimeColumn: cutoff}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	return queryBookings(ctx, r.db, op, query, args)
}

// MarkReviewReminded records that the booking's driver is asked for a review, and reports whether they
// still had to be: another instance may have done it, or the booking may be over in another way.
func (r *BookingRepository) MarkReviewReminded(ctx context.Context, bookingID entity.BookingID) (bool, error) {
	const op = "postgres.(BookingRepository).MarkReviewReminded"

	query, args, err := r.db.Builder.
		Update(bookingTable).
		Set(reviewRemindedAtColumn, time.Now()).
		Where(sq.Eq{
			idColumn: bookingID.UUID(), statusColumn: string(entity.BookingStatusActive),
			deletedAtColumn: nil, reviewRemindedAtColumn: nil,
		}).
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

// changeStatus is the compare-and-set update of every status change.
func (r *BookingRepository) changeStatus(bookingID entity.BookingID, from, to entity.BookingStatus) sq.UpdateBuilder {
	return r.db.Builder.
		Update(bookingTable).
		Set(statusColumn, string(to)).
		Set(updatedAtColumn, time.Now()).
		Where(sq.Eq{idColumn: bookingID.UUID(), statusColumn: string(from), deletedAtColumn: nil})
}

// activate runs an update that makes a booking active, in tx. Its first statement takes the advisory
// lock of the booking's parking. The lock is taken before any row is locked, so every confirm of a
// parking acquires its locks in the same order and none of them can deadlock with another. The lock is
// released when the transaction ends; it is transaction-level on purpose, because a session-level lock
// would stay held by a pooled connection if an unlock were missed.
func activate(ctx context.Context, tx pgx.Tx, bookingID entity.BookingID, update string, updateArgs []any) error {
	// A plain SELECT takes no row lock, and parking_id never changes, so reading it here is safe.
	if _, err := tx.Exec(ctx, confirmLockQuery, confirmLockClass, bookingID.UUID()); err != nil {
		return fmt.Errorf("lock the parking's confirms: %w", err)
	}

	tag, err := tx.Exec(ctx, update, updateArgs...)

	return changeStatusResult("confirm", tag, err)
}

// querier runs a query on the pool or in a transaction.
type querier interface {
	Query(ctx context.Context, query string, args ...any) (pgx.Rows, error)
}

func queryBookings(ctx context.Context, q querier, op, query string, args []any) ([]*aggregate.Booking, error) {
	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: query: %w", op, err)
	}

	defer rows.Close()

	bookings := make([]*aggregate.Booking, 0)

	for rows.Next() {
		var d dto.BookingDTO
		if err = rows.Scan(d.ScanDest()...); err != nil {
			return nil, fmt.Errorf("%s: scan: %w", op, err)
		}

		bookings = append(bookings, d.ToEntity())
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate: %w", op, err)
	}

	return bookings, nil
}

// changeStatusResult turns the outcome of a ChangeStatus update into the repository's errors.
func changeStatusResult(op string, tag pgconn.CommandTag, err error) error {
	if err != nil {
		return translate(op, err)
	}

	if tag.RowsAffected() == 0 {
		return repoerrs.ErrBookingStatusChanged
	}

	return nil
}

// translate returns the repository sentinel for a Postgres error, or err, wrapped with op.
// booking_no_overlap is the schema's only exclusion constraint, so an exclusion violation
// means another active booking holds the slot; the other codes are postgres.TranslatePostgresErr's.
func translate(op string, err error) error {
	if postgres.ExclusionViolation(err) {
		return fmt.Errorf("%s: %w", op, repoerrs.ErrBookingSlotTaken)
	}

	translated := postgres.TranslatePostgresErr(err)
	if !errors.Is(translated, err) {
		return fmt.Errorf("%s: %w", op, translated)
	}

	return fmt.Errorf("%s: %w", op, err)
}
