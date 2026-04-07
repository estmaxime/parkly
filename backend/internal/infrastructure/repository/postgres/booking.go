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

type bookingRepository struct {
	db *postgres.DB
}

func NewBookingRepository(db *postgres.DB) *bookingRepository {
	return &bookingRepository{db: db}
}

func (r *bookingRepository) Create(ctx context.Context, booking *aggregate.Booking) (uuid.UUID, error) {
	const op = "postgres.(bookingRepository).Create"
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
		return uuid.Nil, fmt.Errorf("%s: failed to execute query: %w", op, err)
	}

	return id, nil
}

func (r *bookingRepository) GetByID(ctx context.Context, bookingID entity.BookingID) (*aggregate.Booking, error) {
	const op = "postgres.(bookingRepository).GetByID"
	var bookingDTO dto.BookingDTO
	query, args, err := r.db.Builder.
		Select(idColumn, parkingIDColumn, userIDColumn,
			statusColumn, startTimeColumn, endTimeColumn,
			totalPriceColumn, createdAtColumn, updatedAtColumn, deletedAtColumn).
		From(bookingTable).
		Where(sq.And{sq.Eq{idColumn: bookingID.UUID()}, sq.Expr(deletedAtColumn + " IS NULL")}).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("%s: failed to init query: %w", op, err)
	}

	err = r.db.QueryRow(ctx, query, args...).Scan(&bookingDTO.ID, &bookingDTO.ParkingID, &bookingDTO.UserID,
		&bookingDTO.Status, &bookingDTO.StartTime, &bookingDTO.EndTime,
		&bookingDTO.TotalPrice, &bookingDTO.CreatedAt, &bookingDTO.UpdatedAt, &bookingDTO.DeletedAt)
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

func (r *bookingRepository) GetByUserID(ctx context.Context, userID entity.UserID, limit, offset uint64) ([]*aggregate.Booking, error) {
	filter := &application.BookingFilter{UserID: &userID}
	return r.GetAll(ctx, filter, limit, offset)
}

func (r *bookingRepository) GetAll(ctx context.Context, filter *application.BookingFilter, limit, offset uint64) ([]*aggregate.Booking, error) {
	const op = "postgres.(bookingRepository).GetAll"

	where := buildBookingSQLFilter(filter)
	where = append(where, sq.Expr(deletedAtColumn+" IS NULL"))
	builder := r.db.Builder.
		Select(idColumn, parkingIDColumn, userIDColumn,
			statusColumn, startTimeColumn, endTimeColumn,
			totalPriceColumn, createdAtColumn, updatedAtColumn, deletedAtColumn).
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

	bookings := make([]*aggregate.Booking, 0, 32)
	for rows.Next() {
		var bookingDTO dto.BookingDTO
		err = rows.Scan(&bookingDTO.ID, &bookingDTO.ParkingID, &bookingDTO.UserID,
			&bookingDTO.Status, &bookingDTO.StartTime, &bookingDTO.EndTime,
			&bookingDTO.TotalPrice, &bookingDTO.CreatedAt, &bookingDTO.UpdatedAt, &bookingDTO.DeletedAt)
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

func (r *bookingRepository) Delete(ctx context.Context, bookingID entity.BookingID) error {
	const op = "postgres.(bookingRepository).Delete"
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

func (r *bookingRepository) ChangeStatus(ctx context.Context, bookingID entity.BookingID, status entity.BookingStatus) error {
	const op = "postgres.(bookingRepository).ChangeStatus"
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

func (r *bookingRepository) ExistsByUserAndParking(ctx context.Context, userID, parkingID uuid.UUID) (bool, error) {
	const op = "postgres.(bookingRepository).ExistsByUserAndParking"
	query, args, err := r.db.Builder.
		Select("1").
		From(bookingTable).
		Where(sq.And{
			sq.Eq{userIDColumn: userID},
			sq.Eq{parkingIDColumn: parkingID},
			sq.Eq{statusColumn: string(entity.BookingStatusCompleted)},
			sq.Expr(deletedAtColumn + " IS NULL"),
		}).
		Limit(1).
		ToSql()
	if err != nil {
		return false, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return false, fmt.Errorf("%s: execute query: %w", op, err)
	}
	defer rows.Close()
	return rows.Next(), nil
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
