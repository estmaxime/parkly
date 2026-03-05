package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"parkly-backend/internal/domain/entities"
	repoerrors "parkly-backend/internal/repositories/errors"
	"parkly-backend/pkg/postgre"

	"github.com/google/uuid"
)

type ParkingPostgresRepo struct {
	db postgre.DBInteraction
}

func NewParkingPostgresRepo(db postgre.DBInteraction) *ParkingPostgresRepo {
	return &ParkingPostgresRepo{db: db}
}

func (r *ParkingPostgresRepo) Create(ctx context.Context, parking *entities.Parking) error {
	const query = `
insert into parking (
	id,
	owner_id,
	title,
	description,
	address,
	latitude,
	longitude,
	spot_type,
	max_vehicle_size,
	hourly_rate,
	daily_rate,
	minimum_booking_duration_hours,
	rating,
	total_bookings,
	entry_instructions,
	no_overnight_parking,
	overnight_removal_time,
	requires_call_before_arrival,
	call_before_arrival_minutes,
	requires_entry_code,
	entry_code,
	created_at,
	updated_at
) values (
	$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23
)`

	_, err := r.db.ExecContext(
		ctx,
		query,
		parking.ID,
		parking.OwnerID,
		parking.Title,
		parking.Description,
		parking.Address,
		parking.Latitude,
		parking.Longitude,
		string(parking.SpotType),
		string(parking.MaxVehicleSize),
		parking.HourlyRate,
		parking.DailyRate,
		parking.MinimumBookingDurationHours,
		parking.Rating,
		parking.TotalBookings,
		parking.EntryInstructions,
		parking.NoOvernightParking,
		parseTimeOfDay(parking.OvernightRemovalTime),
		parking.RequiresCallBeforeArrival,
		parking.CallBeforeArrivalMinutes,
		parking.RequiresEntryCode,
		parking.EntryCode,
		parking.CreatedAt,
		parking.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create parking %s: %w", parking.ID, err)
	}
	return nil
}

func (r *ParkingPostgresRepo) GetByID(ctx context.Context, id uuid.UUID) (*entities.Parking, error) {
	const query = `
select
	id,
	owner_id,
	title,
	description,
	address,
	latitude,
	longitude,
	spot_type,
	max_vehicle_size,
	hourly_rate,
	daily_rate,
	minimum_booking_duration_hours,
	rating,
	total_bookings,
	entry_instructions,
	no_overnight_parking,
	overnight_removal_time,
	requires_call_before_arrival,
	call_before_arrival_minutes,
	requires_entry_code,
	entry_code,
	created_at,
	updated_at
from parking
where id = $1`

	row := r.db.QueryRowContext(ctx, query, id)
	parking, err := scanParking(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repoerrors.NewParkingNotFoundError(id)
		}
		return nil, fmt.Errorf("get parking %s: %w", id, err)
	}
	return parking, nil
}

func (r *ParkingPostgresRepo) List(ctx context.Context) ([]*entities.Parking, error) {
	const query = `
select
	id,
	owner_id,
	title,
	description,
	address,
	latitude,
	longitude,
	spot_type,
	max_vehicle_size,
	hourly_rate,
	daily_rate,
	minimum_booking_duration_hours,
	rating,
	total_bookings,
	entry_instructions,
	no_overnight_parking,
	overnight_removal_time,
	requires_call_before_arrival,
	call_before_arrival_minutes,
	requires_entry_code,
	entry_code,
	created_at,
	updated_at
from parking
order by created_at desc`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list parkings: %w", err)
	}
	defer rows.Close()

	var out []*entities.Parking
	for rows.Next() {
		parking, err := scanParking(rows)
		if err != nil {
			return nil, fmt.Errorf("scan parking: %w", err)
		}
		out = append(out, parking)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate parkings: %w", err)
	}
	return out, nil
}

func (r *ParkingPostgresRepo) ListByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]*entities.Parking, error) {
	const query = `
select
	id,
	owner_id,
	title,
	description,
	address,
	latitude,
	longitude,
	spot_type,
	max_vehicle_size,
	hourly_rate,
	daily_rate,
	minimum_booking_duration_hours,
	rating,
	total_bookings,
	entry_instructions,
	no_overnight_parking,
	overnight_removal_time,
	requires_call_before_arrival,
	call_before_arrival_minutes,
	requires_entry_code,
	entry_code,
	created_at,
	updated_at
from parking
where owner_id = $1
order by created_at desc`

	rows, err := r.db.QueryContext(ctx, query, ownerID)
	if err != nil {
		return nil, fmt.Errorf("list parkings by owner %s: %w", ownerID, err)
	}
	defer rows.Close()

	var out []*entities.Parking
	for rows.Next() {
		parking, err := scanParking(rows)
		if err != nil {
			return nil, fmt.Errorf("scan parking: %w", err)
		}
		out = append(out, parking)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate parkings by owner: %w", err)
	}
	return out, nil
}

func (r *ParkingPostgresRepo) Update(ctx context.Context, parking *entities.Parking) error {
	const query = `
update parking set
	owner_id = $2,
	title = $3,
	description = $4,
	address = $5,
	latitude = $6,
	longitude = $7,
	spot_type = $8,
	max_vehicle_size = $9,
	hourly_rate = $10,
	daily_rate = $11,
	minimum_booking_duration_hours = $12,
	rating = $13,
	total_bookings = $14,
	entry_instructions = $15,
	no_overnight_parking = $16,
	overnight_removal_time = $17,
	requires_call_before_arrival = $18,
	call_before_arrival_minutes = $19,
	requires_entry_code = $20,
	entry_code = $21,
	created_at = $22,
	updated_at = $23
where id = $1`

	_, err := r.db.ExecContext(
		ctx,
		query,
		parking.ID,
		parking.OwnerID,
		parking.Title,
		parking.Description,
		parking.Address,
		parking.Latitude,
		parking.Longitude,
		string(parking.SpotType),
		string(parking.MaxVehicleSize),
		parking.HourlyRate,
		parking.DailyRate,
		parking.MinimumBookingDurationHours,
		parking.Rating,
		parking.TotalBookings,
		parking.EntryInstructions,
		parking.NoOvernightParking,
		parseTimeOfDay(parking.OvernightRemovalTime),
		parking.RequiresCallBeforeArrival,
		parking.CallBeforeArrivalMinutes,
		parking.RequiresEntryCode,
		parking.EntryCode,
		parking.CreatedAt,
		parking.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("update parking %s: %w", parking.ID, err)
	}
	return nil
}

func (r *ParkingPostgresRepo) Delete(ctx context.Context, id uuid.UUID) error {
	const query = `delete from parking where id = $1`
	if _, err := r.db.ExecContext(ctx, query, id); err != nil {
		return fmt.Errorf("delete parking %s: %w", id, err)
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanParking(s scanner) (*entities.Parking, error) {
	var parking entities.Parking
	var spotType string
	var maxVehicleSize string
	var overnightRemovalTime sql.NullTime

	err := s.Scan(
		&parking.ID,
		&parking.OwnerID,
		&parking.Title,
		&parking.Description,
		&parking.Address,
		&parking.Latitude,
		&parking.Longitude,
		&spotType,
		&maxVehicleSize,
		&parking.HourlyRate,
		&parking.DailyRate,
		&parking.MinimumBookingDurationHours,
		&parking.Rating,
		&parking.TotalBookings,
		&parking.EntryInstructions,
		&parking.NoOvernightParking,
		&overnightRemovalTime,
		&parking.RequiresCallBeforeArrival,
		&parking.CallBeforeArrivalMinutes,
		&parking.RequiresEntryCode,
		&parking.EntryCode,
		&parking.CreatedAt,
		&parking.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	parking.SpotType = entities.SpotType(spotType)
	parking.MaxVehicleSize = entities.VehicleSize(maxVehicleSize)
	if overnightRemovalTime.Valid {
		parking.OvernightRemovalTime = sql.NullString{
			String: overnightRemovalTime.Time.Format("15:04"),
			Valid:  true,
		}
	}

	return &parking, nil
}

func parseTimeOfDay(value sql.NullString) sql.NullTime {
	if !value.Valid {
		return sql.NullTime{}
	}

	layouts := []string{"15:04:05", "15:04"}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, value.String); err == nil {
			return sql.NullTime{Time: parsed, Valid: true}
		}
	}

	return sql.NullTime{}
}
