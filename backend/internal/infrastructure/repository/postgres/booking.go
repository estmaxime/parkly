package postgres

import (
	"context"
	"fmt"
	sq "github.com/Masterminds/squirrel"
	application "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/postgres/dto"
	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
	"time"
)

type bookingRepository struct {
	db *postgres.DB
}

func NewBookingRepository(db *postgres.DB) *bookingRepository {
	return &bookingRepository{db: db}
}

func (r *bookingRepository) Create(ctx context.Context, booking *aggregates.Booking) (uuid.UUID, error) {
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

func (r *bookingRepository) GetByID(ctx context.Context, bookingID entities.BookingID) (*aggregates.Booking, error) {
	const op = "postgres.(bookingRepository).GetByID"
	var bookingDTO dto.BookingDTO
	query, args, err := r.db.Builder.
		Select(idColumn, parkingIDColumn, userIDColumn,
			statusColumn, startTimeColumn, endTimeColumn,
			totalPriceColumn, createdAtColumn, updatedAtColumn).
		From(bookingTable).
		Where(sq.Eq{idColumn: bookingID.String()}).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("%s: failed to init query: %w", op, err)
	}

	err = r.db.QueryRow(ctx, query, args...).Scan(&bookingDTO.ID, &bookingDTO.ParkingID, &bookingDTO.UserID,
		&bookingDTO.Status, &bookingDTO.StartTime, &bookingDTO.EndTime,
		&bookingDTO.TotalPrice, &bookingDTO.CreatedAt, &bookingDTO.UpdatedAt)
	if err != nil {
		if postgres.NoRowsFound(err) {
			return nil, fmt.Errorf("%s: booking not found: %w", op, err)
		}
		return nil, fmt.Errorf("%s: failed to execute query: %w", op, err)
	}

	booking, err := bookingDTO.ToEntity()
	if err != nil {
		return nil, fmt.Errorf("%s: failed to convert to entity: %w", op, err)
	}
	return booking, nil
}

func (r *bookingRepository) GetAllFilter(ctx context.Context, filter *application.BookingFilter, limit, offset uint64) ([]*aggregates.Booking, error) {
	const op = "postgres.(bookingRepository).GetAllFilter"

	f := buildSQLFilter(filter)

	query, args, err := r.db.Builder.
		Select(idColumn, parkingIDColumn, userIDColumn,
			statusColumn, startTimeColumn, endTimeColumn,
			totalPriceColumn, createdAtColumn, updatedAtColumn).
		From(bookingTable).
		OrderBy("created_at desc").
		Where(f).
		Limit(limit).
		Offset(offset).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: failed to init query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to execute query: %w", op, err)
	}
	defer rows.Close()

	var bookings []*aggregates.Booking
	for rows.Next() {
		var bookingDTO dto.BookingDTO
		err = rows.Scan(&bookingDTO.ID, &bookingDTO.ParkingID, &bookingDTO.UserID,
			&bookingDTO.Status, &bookingDTO.StartTime, &bookingDTO.EndTime,
			&bookingDTO.TotalPrice, &bookingDTO.CreatedAt, &bookingDTO.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("%s: scan: %w", op, err)
		}

		var booking *aggregates.Booking
		booking, err = bookingDTO.ToEntity()
		if err != nil {
			return nil, fmt.Errorf("%s: failed to convert to entity: %w", op, err)
		}
		bookings = append(bookings, booking)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate result rows: %w", op, err)
	}

	return bookings, nil
}

func (r *bookingRepository) UpdateStatus(ctx context.Context, bookingID entities.BookingID, status entities.BookingStatus) error {
	const op = "postgres.(bookingRepository).UpdateStatus"
	query, args, err := r.db.Builder.
		Update(bookingTable).
		Set(statusColumn, status).
		Set(updatedAtColumn, time.Now()).
		Where(sq.Eq{idColumn: bookingID.String()}).
		ToSql()

	if err != nil {
		return fmt.Errorf("%s: failed to init query: %w", op, err)
	}

	_, err = r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: failed to execute query: %w", op, err)
	}
	return nil
}

func (r *bookingRepository) UpdateEndTime(ctx context.Context, bookingID entities.BookingID, endTime time.Time) error {
	const op = "postgres.(bookingRepository).UpdateEndTime"
	query, args, err := r.db.Builder.
		Update(bookingTable).
		Set(endTimeColumn, endTime).
		Set(updatedAtColumn, time.Now()).
		Where(sq.Eq{idColumn: bookingID.String()}).
		ToSql()

	if err != nil {
		return fmt.Errorf("%s: failed to init query: %w", op, err)
	}

	_, err = r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: failed to execute query: %w", op, err)
	}
	return nil
}

func buildSQLFilter(f *application.BookingFilter) sq.And {
	var basic sq.And
	if f.Status != nil {
		basic = append(basic, sq.Eq{statusColumn: *f.Status})
	}

	if f.StartTime != nil {
		basic = append(basic, sq.GtOrEq{startTimeColumn: *f.StartTime})
	}

	if f.EndTime != nil {
		basic = append(basic, sq.LtOrEq{endTimeColumn: *f.EndTime})
	}

	if f.UserID != nil {
		basic = append(basic, sq.Eq{userIDColumn: f.UserID.String()})
	}

	if f.ParkingID != nil {
		basic = append(basic, sq.Eq{parkingIDColumn: f.ParkingID.String()})
	}
	return basic
}
