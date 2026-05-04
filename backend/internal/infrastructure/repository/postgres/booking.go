package postgres

import (
	"context"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	application "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/domain/entity"
	repoerrs "github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/postgres/dto"
	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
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

func (r *BookingRepository) ChangeStatus(ctx context.Context, bookingID entity.BookingID, status entity.BookingStatus) error {
	const op = "postgres.(BookingRepository).ChangeStatus"
	query, args, err := r.db.Builder.
		Update(bookingTable).
		Set(statusColumn, status).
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

// GetActiveEndingBefore returns active bookings whose end_time is in (now, cutoff].
// Used by the booking reminder job to find sessions that are about to expire.
func (r *BookingRepository) GetActiveEndingBefore(ctx context.Context, cutoff time.Time) ([]*aggregate.Booking, error) {
	const op = "postgres.(BookingRepository).GetActiveEndingBefore"

	now := time.Now()
	query, args, err := r.db.Builder.
		Select(idColumn, parkingIDColumn, userIDColumn,
			statusColumn, startTimeColumn, endTimeColumn,
			totalPriceColumn, createdAtColumn, updatedAtColumn).
		From(bookingTable).
		Where(sq.And{
			sq.Eq{statusColumn: string(entity.BookingStatusActive)},
			sq.Expr(deletedAtColumn + " IS NULL"),
			sq.Expr(endTimeColumn+" > ?", now),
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
