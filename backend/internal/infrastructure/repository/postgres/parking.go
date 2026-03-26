package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	application "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/aggregates"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/postgres/dto"
	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
)

// TODO: add search by name for parkings in filters

type parkingRepo struct {
	db *postgres.DB
}

func NewParkingRepository(db *postgres.DB) *parkingRepo {
	return &parkingRepo{db: db}
}

func (r *parkingRepo) CreateParking(ctx context.Context, parking *aggregates.Parking) error {
	const op = "postgres.(parkingRepository).CreateParking"
	parkingDTO := dto.ParkingDBDTOFromEntity(parking)

	query, args, err := r.db.Builder.
		Insert(parkingTable).
		Columns(parkingColumns...).
		Values(parkingDTO.Values()).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build create parking %s query: %w", op, parking.ID, err)
	}

	_, err = r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: create parking %s: %w", op, parking.ID, err)
	}
	return nil
}

func (r *parkingRepo) GetParkingByID(ctx context.Context, id uuid.UUID) (*aggregates.Parking, error) {
	const op = "postgres.(parkingRepository).GetParkingByID"
	query, args, err := r.db.Builder.
		Select(parkingColumns...).
		From(parkingTable).
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build get parking %s query: %w", op, id, err)
	}

	var parkingDTO *dto.ParkingDBDTO
	err = r.db.QueryRow(ctx, query, args...).Scan(&parkingDTO)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrParkingNotFound
		}
		return nil, fmt.Errorf("%s: get parking %s: %w", op, id, err)
	}
	return parkingDTO.ToEntity(), nil
}

// TODO: add filter handling
func (r *parkingRepo) ListParkings(ctx context.Context, filter *application.ParkingFilter, limit, offset uint64) ([]*aggregates.Parking, error) {
	const op = "postgres.(parkingRepository).ListParkings"
	query, args, err := r.db.Builder.
		Select(parkingColumns...).
		From(parkingTable).
		OrderBy("created_at desc").
		Limit(limit).
		Offset(offset).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build list parkings query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: list parkings: %w", op, err)
	}
	defer rows.Close()

	var out []*aggregates.Parking
	for rows.Next() {
		var parkingDTO *dto.ParkingDBDTO
		err = rows.Scan(&parkingDTO)
		if err != nil {
			return nil, fmt.Errorf("%s: scan parking: %w", op, err)
		}
		out = append(out, parkingDTO.ToEntity())
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate parkings: %w", op, err)
	}
	return out, nil
}

func (r *parkingRepo) UpdateParking(ctx context.Context, parking *aggregates.Parking) error {
	parkingDTO := dto.ParkingDBDTOFromEntity(parking)

	query, args, err := r.db.Builder.
		Update(parkingTable).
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

func (r *parkingRepo) DeleteParking(ctx context.Context, id uuid.UUID) error {
	const op = "postgres.(parkingRepository).DeleteParking"
	query, args, err := r.db.Builder.
		Update(parkingTable).
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: query init: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: delete parking: %w", op, err)
	}
	return nil
}
