package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"parkly-backend/internal/domain/entities"
	dtos "parkly-backend/internal/infrastructure/storage/postgres/dto"
	repoerrors "parkly-backend/internal/repositories/errors"
	helpers "parkly-backend/internal/repositories/helpers"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
)

type ParkingPostgresRepo struct {
	db SQLDB
}

var parkingPostgresQueryBuilder = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

var parkingColumns = []string{
	"id",
	"owner_id",
	"title",
	"description",
	"address",
	"latitude",
	"longitude",
	"spot_type",
	"max_vehicle_size",
	"hourly_rate",
	"daily_rate",
	"minimum_booking_duration_hours",
	"rating",
	"total_bookings",
	"entry_instructions",
	"no_overnight_parking",
	"overnight_removal_time",
	"requires_call_before_arrival",
	"call_before_arrival_minutes",
	"requires_entry_code",
	"entry_code",
	"created_at",
	"updated_at",
}

func NewParkingPostgresRepo(db SQLDB) *ParkingPostgresRepo {
	return &ParkingPostgresRepo{db: db}
}

func (r *ParkingPostgresRepo) Create(ctx context.Context, parking *entities.Parking) error {
	dto := dtos.ParkingDBDTOFromEntity(parking)

	query, args, err := parkingPostgresQueryBuilder.
		Insert("parking").
		Columns(parkingColumns...).
		Values(dto.Values()...).
		ToSql()
	if err != nil {
		return fmt.Errorf("build create parking %s query: %w", parking.ID, err)
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("create parking %s: %w", parking.ID, err)
	}
	return nil
}

func (r *ParkingPostgresRepo) GetByID(ctx context.Context, id uuid.UUID) (*entities.Parking, error) {
	query, args, err := parkingPostgresQueryBuilder.
		Select(parkingColumns...).
		From("parking").
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build get parking %s query: %w", id, err)
	}

	row := r.db.QueryRowContext(ctx, query, args...)
	dto, err := helpers.ScanParkingDTO(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repoerrors.NewParkingNotFoundError(id)
		}
		return nil, fmt.Errorf("get parking %s: %w", id, err)
	}
	return dto.ToEntity(), nil
}

func (r *ParkingPostgresRepo) List(ctx context.Context) ([]*entities.Parking, error) {
	query, args, err := parkingPostgresQueryBuilder.
		Select(parkingColumns...).
		From("parking").
		OrderBy("created_at desc").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build list parkings query: %w", err)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list parkings: %w", err)
	}
	defer rows.Close()

	var out []*entities.Parking
	for rows.Next() {
		dto, err := helpers.ScanParkingDTO(rows)
		if err != nil {
			return nil, fmt.Errorf("scan parking: %w", err)
		}
		out = append(out, dto.ToEntity())
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate parkings: %w", err)
	}
	return out, nil
}

func (r *ParkingPostgresRepo) ListByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]*entities.Parking, error) {
	query, args, err := parkingPostgresQueryBuilder.
		Select(parkingColumns...).
		From("parking").
		Where(sq.Eq{"owner_id": ownerID}).
		OrderBy("created_at desc").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build list parkings by owner %s query: %w", ownerID, err)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list parkings by owner %s: %w", ownerID, err)
	}
	defer rows.Close()

	var out []*entities.Parking
	for rows.Next() {
		dto, err := helpers.ScanParkingDTO(rows)
		if err != nil {
			return nil, fmt.Errorf("scan parking: %w", err)
		}
		out = append(out, dto.ToEntity())
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate parkings by owner: %w", err)
	}
	return out, nil
}

func (r *ParkingPostgresRepo) Update(ctx context.Context, parking *entities.Parking) error {
	dto := dtos.ParkingDBDTOFromEntity(parking)

	query, args, err := parkingPostgresQueryBuilder.
		Update("parking").
		Set("owner_id", dto.OwnerID).
		Set("title", dto.Title).
		Set("description", dto.Description).
		Set("address", dto.Address).
		Set("latitude", dto.Latitude).
		Set("longitude", dto.Longitude).
		Set("spot_type", dto.SpotType).
		Set("max_vehicle_size", dto.MaxVehicleSize).
		Set("hourly_rate", dto.HourlyRate).
		Set("daily_rate", dto.DailyRate).
		Set("minimum_booking_duration_hours", dto.MinimumBookingDurationHours).
		Set("rating", dto.Rating).
		Set("total_bookings", dto.TotalBookings).
		Set("entry_instructions", dto.EntryInstructions).
		Set("no_overnight_parking", dto.NoOvernightParking).
		Set("overnight_removal_time", dto.OvernightRemovalTime).
		Set("requires_call_before_arrival", dto.RequiresCallBeforeArrival).
		Set("call_before_arrival_minutes", dto.CallBeforeArrivalMinutes).
		Set("requires_entry_code", dto.RequiresEntryCode).
		Set("entry_code", dto.EntryCode).
		Set("created_at", dto.CreatedAt).
		Set("updated_at", dto.UpdatedAt).
		Where(sq.Eq{"id": dto.ID}).
		ToSql()
	if err != nil {
		return fmt.Errorf("build update parking %s query: %w", parking.ID, err)
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update parking %s: %w", parking.ID, err)
	}
	return nil
}

func (r *ParkingPostgresRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query, args, err := parkingPostgresQueryBuilder.
		Delete("parking").
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return fmt.Errorf("build delete parking %s query: %w", id, err)
	}

	if _, err := r.db.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("delete parking %s: %w", id, err)
	}
	return nil
}
