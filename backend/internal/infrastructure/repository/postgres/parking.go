package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/postgres/dto"
	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/jackc/pgx/v5"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
)

type parkingPostgresRepo struct {
	db *postgres.DB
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

func NewParkingRepository(db *postgres.DB) *parkingPostgresRepo {
	return &parkingPostgresRepo{db: db}
}

func (r *parkingPostgresRepo) CreateParking(ctx context.Context, parking *aggregates.Parking) error {
	parkingDTO := dto.ParkingDBDTOFromEntity(parking)

	query, args, err := parkingPostgresQueryBuilder.
		Insert("parking").
		Columns(parkingColumns...).
		Values(parkingDTO.Values()).
		ToSql()
	if err != nil {
		return fmt.Errorf("build create parking %s query: %w", parking.ID, err)
	}

	_, err = r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("create parking %s: %w", parking.ID, err)
	}
	return nil
}

func (r *parkingPostgresRepo) GetParkingByID(ctx context.Context, id uuid.UUID) (*aggregates.Parking, error) {
	query, args, err := parkingPostgresQueryBuilder.
		Select(parkingColumns...).
		From("parking").
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build get parking %s query: %w", id, err)
	}

	var parkingDTO *dto.ParkingDBDTO
	err = r.db.QueryRow(ctx, query, args...).Scan(&parkingDTO)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrParkingNotFound
		}
		return nil, fmt.Errorf("get parking %s: %w", id, err)
	}
	return parkingDTO.ToEntity(), nil
}

func (r *parkingPostgresRepo) ListParkings(ctx context.Context) ([]*aggregates.Parking, error) {
	query, args, err := parkingPostgresQueryBuilder.
		Select(parkingColumns...).
		From("parking").
		OrderBy("created_at desc").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build list parkings query: %w", err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list parkings: %w", err)
	}
	defer rows.Close()

	var out []*aggregates.Parking
	for rows.Next() {
		var parkingDTO *dto.ParkingDBDTO
		err = rows.Scan(&parkingDTO)
		if err != nil {
			return nil, fmt.Errorf("scan parking: %w", err)
		}
		out = append(out, parkingDTO.ToEntity())
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate parkings: %w", err)
	}
	return out, nil
}

func (r *parkingPostgresRepo) ListParkingsByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]*aggregates.Parking, error) {
	query, args, err := parkingPostgresQueryBuilder.
		Select(parkingColumns...).
		From("parking").
		Where(sq.Eq{"owner_id": ownerID}).
		OrderBy("created_at desc").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build list parkings by owner %s query: %w", ownerID, err)
	}

	var rows pgx.Rows
	rows, err = r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list parkings by owner %s: %w", ownerID, err)
	}
	defer rows.Close()

	var out []*aggregates.Parking
	for rows.Next() {
		var parkingDTO *dto.ParkingDBDTO
		err = rows.Scan(&parkingDTO)
		if err != nil {
			return nil, fmt.Errorf("scan parking: %w", err)
		}
		out = append(out, parkingDTO.ToEntity())
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate parkings by owner: %w", err)
	}
	return out, nil
}

func (r *parkingPostgresRepo) UpdateParking(ctx context.Context, parking *aggregates.Parking) error {
	parkingDTO := dto.ParkingDBDTOFromEntity(parking)

	query, args, err := parkingPostgresQueryBuilder.
		Update("parking").
		Set("owner_id", parkingDTO.OwnerID).
		Set("title", parkingDTO.Title).
		Set("description", parkingDTO.Description).
		Set("address", parkingDTO.Address).
		Set("latitude", parkingDTO.Latitude).
		Set("longitude", parkingDTO.Longitude).
		Set("spot_type", parkingDTO.SpotType).
		Set("max_vehicle_size", parkingDTO.MaxVehicleSize).
		Set("hourly_rate", parkingDTO.HourlyRate).
		Set("daily_rate", parkingDTO.DailyRate).
		Set("minimum_booking_duration_hours", parkingDTO.MinimumBookingDurationHours).
		Set("rating", parkingDTO.Rating).
		Set("total_bookings", parkingDTO.TotalBookings).
		Set("entry_instructions", parkingDTO.EntryInstructions).
		Set("no_overnight_parking", parkingDTO.NoOvernightParking).
		Set("overnight_removal_time", parkingDTO.OvernightRemovalTime).
		Set("requires_call_before_arrival", parkingDTO.RequiresCallBeforeArrival).
		Set("call_before_arrival_minutes", parkingDTO.CallBeforeArrivalMinutes).
		Set("requires_entry_code", parkingDTO.RequiresEntryCode).
		Set("entry_code", parkingDTO.EntryCode).
		Set("created_at", parkingDTO.CreatedAt).
		Set("updated_at", parkingDTO.UpdatedAt).
		Where(sq.Eq{"id": parkingDTO.ID}).
		ToSql()
	if err != nil {
		return fmt.Errorf("build update parking %s query: %w", parking.ID, err)
	}

	_, err = r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update parking %s: %w", parking.ID, err)
	}
	return nil
}

func (r *parkingPostgresRepo) DeleteParking(ctx context.Context, id uuid.UUID) error {
	query, args, err := parkingPostgresQueryBuilder.
		Delete("parking").
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return fmt.Errorf("build delete parking %s query: %w", id, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("delete parking %s: %w", id, err)
	}
	return nil
}
