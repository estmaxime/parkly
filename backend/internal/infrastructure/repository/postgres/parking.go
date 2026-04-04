package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	appdto "github.com/PureTeamLead/parkly/internal/application/dto"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/postgres/dto"
	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type parkingRepo struct {
	db *postgres.DB
}

func NewParkingRepository(db *postgres.DB) *parkingRepo {
	return &parkingRepo{db: db}
}

func (r *parkingRepo) CreateParking(ctx context.Context, parking *aggregate.Parking, photos []*aggregate.ParkingPhoto) error {
	const op = "postgres.(parkingRepository).CreateParking"

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("%s: begin tx: %w", op, err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	parkingDTO := dto.ParkingDBDTOFromEntity(parking)
	parkingQuery, parkingArgs, err := r.db.Builder.
		Insert(parkingTable).
		Columns(parkingColumns...).
		Values(parkingDTO.Values()...).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build insert parking query: %w", op, err)
	}
	if _, err = tx.Exec(ctx, parkingQuery, parkingArgs...); err != nil {
		return fmt.Errorf("%s: insert parking: %w", op, err)
	}

	for _, photo := range photos {
		photoDTO := dto.ParkingPhotoDBDTOFromEntity(photo)
		photoQuery, photoArgs, qErr := r.db.Builder.
			Insert(parkingPhotoTable).
			Columns(parkingPhotoColumns...).
			Values(photoDTO.ID, photoDTO.ParkingID, photoDTO.Image, photoDTO.IsCover, photoDTO.SortOrder).
			ToSql()
		if qErr != nil {
			err = fmt.Errorf("%s: build insert photo query: %w", op, qErr)
			return err
		}
		if _, err = tx.Exec(ctx, photoQuery, photoArgs...); err != nil {
			return fmt.Errorf("%s: insert photo %s: %w", op, photo.ID, err)
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: commit tx: %w", op, err)
	}
	return nil
}

func (r *parkingRepo) GetParkingByID(ctx context.Context, id uuid.UUID) (*aggregate.Parking, error) {
	const op = "postgres.(parkingRepository).GetParkingByID"
	query, args, err := r.db.Builder.
		Select(parkingColumns...).
		From(parkingTable).
		Where(sq.And{sq.Eq{idColumn: id}, sq.Expr(deletedAtColumn + " IS NULL")}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build get parking %s query: %w", op, id, err)
	}

	row := r.db.QueryRow(ctx, query, args...)
	parkingDTO, err := scanParkingRow(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrParkingNotFound
		}
		return nil, fmt.Errorf("%s: get parking %s: %w", op, id, err)
	}
	return parkingDTO.ToEntity(), nil
}

func (r *parkingRepo) ListParkings(ctx context.Context, filter *appdto.ListingFilter, limit, offset uint64) ([]*aggregate.Parking, error) {
	const op = "postgres.(parkingRepository).ListParkings"

	where := buildListingWhere(filter)
	builder := r.db.Builder.
		Select(parkingColumns...).
		From(parkingTable).
		Where(where).
		OrderBy(createdAtColumn + " desc")

	if limit > 0 {
		builder = builder.Limit(limit)
	}
	if offset > 0 {
		builder = builder.Offset(offset)
	}

	query, args, err := builder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build list parkings query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: list parkings: %w", op, err)
	}
	defer rows.Close()

	out := make([]*aggregate.Parking, 0, 32)
	for rows.Next() {
		parkingDTO, scanErr := scanParkingRow(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("%s: scan parking: %w", op, scanErr)
		}
		out = append(out, parkingDTO.ToEntity())
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate parkings: %w", op, err)
	}
	return out, nil
}

func (r *parkingRepo) UpdateParking(ctx context.Context, parking *aggregate.Parking) error {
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

func buildListingWhere(filter *appdto.ListingFilter) sq.And {
	where := sq.And{sq.Expr(deletedAtColumn + " IS NULL")}
	if filter == nil {
		return where
	}

	if filter.OwnerID != nil {
		where = append(where, sq.Eq{"owner_id": *filter.OwnerID})
	}
	if filter.Query != "" {
		pattern := "%" + filter.Query + "%"
		where = append(where, sq.Or{
			sq.ILike{"title": pattern},
			sq.Like{"address": pattern},
		})
	}
	if filter.SpotType != "" {
		where = append(where, sq.Eq{"spot_type": filter.SpotType})
	}
	if filter.VehicleType != "" {
		where = append(where, sq.Expr("(CASE "+
			"WHEN max_vehicle_size='compact' THEN 1 "+
			"WHEN max_vehicle_size='suv' THEN 2 "+
			"WHEN max_vehicle_size='van' THEN 3 ELSE 0 END) >= "+
			"(CASE WHEN ?='compact' THEN 1 WHEN ?='suv' THEN 2 WHEN ?='van' THEN 3 ELSE 0 END)",
			filter.VehicleType, filter.VehicleType, filter.VehicleType))
	}

	pricingMode := filter.PricingMode
	if pricingMode == "" {
		pricingMode = "hour"
	}
	priceExpr := "COALESCE(CASE WHEN ? = 'day' THEN daily_rate ELSE hourly_rate END, hourly_rate, daily_rate, 0)"
	if filter.PriceMin != nil {
		where = append(where, sq.Expr(priceExpr+" >= ?", pricingMode, *filter.PriceMin))
	}
	if filter.PriceMax != nil {
		where = append(where, sq.Expr(priceExpr+" <= ?", pricingMode, *filter.PriceMax))
	}

	return where
}

type parkingScanner interface {
	Scan(dest ...any) error
}

func scanParkingRow(s parkingScanner) (*dto.ParkingDBDTO, error) {
	parkingDTO := &dto.ParkingDBDTO{}
	err := s.Scan(
		&parkingDTO.ID,
		&parkingDTO.OwnerID,
		&parkingDTO.Title,
		&parkingDTO.Description,
		&parkingDTO.Address,
		&parkingDTO.Latitude,
		&parkingDTO.Longitude,
		&parkingDTO.SpotType,
		&parkingDTO.MaxVehicleSize,
		&parkingDTO.HourlyRate,
		&parkingDTO.DailyRate,
		&parkingDTO.MinimumBookingDurationHours,
		&parkingDTO.EntryInstructions,
		&parkingDTO.NoOvernightParking,
		&parkingDTO.OvernightRemovalTime,
		&parkingDTO.RequiresCallBeforeArrival,
		&parkingDTO.CallBeforeArrivalMinutes,
		&parkingDTO.RequiresEntryCode,
		&parkingDTO.EntryCode,
		&parkingDTO.CreatedAt,
		&parkingDTO.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return parkingDTO, nil
}
