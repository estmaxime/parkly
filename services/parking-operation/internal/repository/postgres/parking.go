package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	sq "github.com/Masterminds/squirrel"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/parking-operation/internal/repository/errs"
	"github.com/estmaxime/parkly/services/parking-operation/internal/repository/postgres/dto"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service"
	appdto "github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
)

var (
	_ service.ParkingRepository = (*ParkingRepository)(nil)
	_ service.ParkingReader     = (*ParkingRepository)(nil)
)

// ParkingRepository stores listings in parkings.
type ParkingRepository struct {
	db *postgres.DB
}

// NewParkingRepository returns a ParkingRepository on db.
func NewParkingRepository(db *postgres.DB) *ParkingRepository {
	return &ParkingRepository{db: db}
}

// CreateParking inserts a listing.
func (r *ParkingRepository) CreateParking(ctx context.Context, parking *aggregate.Parking) error {
	query, args, err := r.db.Builder.
		Insert(parkingTable).
		Columns(parkingColumns()...).
		Values(dto.ParkingFromEntity(parking).Values()...).
		ToSql()
	if err != nil {
		return fmt.Errorf("build insert parking query: %w", err)
	}

	if _, err := r.db.Exec(ctx, query, args...); err != nil {
		return translate(fmt.Errorf("insert parking %s: %w", parking.ID, err))
	}

	return nil
}

// GetParkingByID returns a listing that isn't deleted, with its stats.
func (r *ParkingRepository) GetParkingByID(ctx context.Context, id uuid.UUID) (*appdto.Parking, error) {
	var row dto.Parking
	if err := r.db.QueryRow(ctx, getParkingQuery, id).Scan(row.ScanDest()...); err != nil {
		if postgres.NoRowsFound(err) {
			return nil, errs.ErrParkingNotFound
		}

		return nil, fmt.Errorf("get parking %s: %w", id, err)
	}

	return row.ToApplication(), nil
}

// ListParkingsByOwner returns one page of an owner's listings, newest first.
func (r *ParkingRepository) ListParkingsByOwner(
	ctx context.Context,
	ownerID uuid.UUID,
	limit, offset uint64,
) ([]*appdto.Parking, error) {
	rows, err := r.db.Query(ctx, listOwnerParkingsQuery, ownerID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list parkings of %s: %w", ownerID, err)
	}
	defer rows.Close()

	out := make([]*appdto.Parking, 0)

	for rows.Next() {
		var row dto.Parking
		if err := rows.Scan(row.ScanDest()...); err != nil {
			return nil, fmt.Errorf("scan parking: %w", err)
		}

		out = append(out, row.ToApplication())
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate parkings: %w", err)
	}

	return out, nil
}

// CountParkings returns the number of listings that aren't deleted.
func (r *ParkingRepository) CountParkings(ctx context.Context) (int64, error) {
	query, args, err := r.db.Builder.
		Select("COUNT(*)").
		From(parkingTable).
		Where(sq.Eq{deletedAtColumn: nil}).
		ToSql()
	if err != nil {
		return 0, fmt.Errorf("build count parkings query: %w", err)
	}

	var count int64
	if err := r.db.QueryRow(ctx, query, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("count parkings: %w", err)
	}

	return count, nil
}

// UpdateParking locks the listing's row, lets apply change the listing and
// writes the result, in one transaction. An error from apply is returned
// unchanged and nothing is written.
func (r *ParkingRepository) UpdateParking(ctx context.Context, id uuid.UUID, apply func(parking *aggregate.Parking) error) error {
	return r.db.InTx(ctx, postgres.ReadCommitted, func(tx pgx.Tx) error {
		var row dto.Parking
		if err := tx.QueryRow(ctx, lockParkingQuery, id).Scan(row.ColumnDest()...); err != nil {
			if postgres.NoRowsFound(err) {
				return errs.ErrParkingNotFound
			}

			return translate(fmt.Errorf("lock parking %s: %w", id, err))
		}

		parking := row.ToEntity()
		if err := apply(parking); err != nil {
			return err
		}

		query, args, err := updateParkingQuery(r.db.Builder, dto.ParkingFromEntity(parking)).ToSql()
		if err != nil {
			return fmt.Errorf("build update parking query: %w", err)
		}

		if _, err := tx.Exec(ctx, query, args...); err != nil {
			return translate(fmt.Errorf("update parking %s: %w", id, err))
		}

		return nil
	})
}

// DeleteParking soft-deletes a listing and returns it.
func (r *ParkingRepository) DeleteParking(ctx context.Context, id uuid.UUID) (*appdto.DeletedListing, error) {
	deleted, err := r.deleteWhere(ctx, sq.Eq{idColumn: id})
	if err != nil {
		return nil, fmt.Errorf("delete parking %s: %w", id, err)
	}

	if len(deleted) == 0 {
		return nil, errs.ErrParkingNotFound
	}

	return &deleted[0], nil
}

// DeleteParkingsByOwner soft-deletes every listing of an owner and returns them. It is for the
// user service's "user deleted" event.
func (r *ParkingRepository) DeleteParkingsByOwner(ctx context.Context, ownerID uuid.UUID) ([]appdto.DeletedListing, error) {
	deleted, err := r.deleteWhere(ctx, sq.Eq{ownerIDColumn: ownerID})
	if err != nil {
		return nil, fmt.Errorf("delete parkings of %s: %w", ownerID, err)
	}

	return deleted, nil
}

// SetBookingCount stores how many bookings a listing has had. An unknown listing is ignored.
func (r *ParkingRepository) SetBookingCount(ctx context.Context, id uuid.UUID, total int) error {
	if _, err := r.db.Exec(ctx, setBookingCountQuery, id, total); err != nil {
		return translate(fmt.Errorf("set booking count of parking %s: %w", id, err))
	}

	return nil
}

// deleteWhere soft-deletes the listings that match where and aren't deleted yet.
func (r *ParkingRepository) deleteWhere(ctx context.Context, where sq.Eq) ([]appdto.DeletedListing, error) {
	query, args, err := r.db.Builder.
		Update(parkingTable).
		Set(deletedAtColumn, time.Now()).
		Where(where).
		Where(sq.Eq{deletedAtColumn: nil}).
		Suffix("RETURNING " + idColumn + ", " + ownerIDColumn + ", title").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, translate(err)
	}
	defer rows.Close()

	deleted := make([]appdto.DeletedListing, 0)

	for rows.Next() {
		var listing appdto.DeletedListing
		if err := rows.Scan(&listing.ID, &listing.OwnerID, &listing.Title); err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}

		deleted = append(deleted, listing)
	}

	if err := rows.Err(); err != nil {
		return nil, translate(err)
	}

	return deleted, nil
}

// updateParkingQuery writes every column of row except its id, owner and creation time.
func updateParkingQuery(builder sq.StatementBuilderType, row *dto.Parking) sq.UpdateBuilder {
	return builder.
		Update(parkingTable).
		SetMap(map[string]any{
			"title":                          row.Title,
			"description":                    row.Description,
			"address":                        row.Address,
			"latitude":                       row.Latitude,
			"longitude":                      row.Longitude,
			"spot_type":                      row.SpotType,
			"max_vehicle_size":               row.MaxVehicleSize,
			"hourly_rate":                    row.HourlyRate,
			"daily_rate":                     row.DailyRate,
			"minimum_booking_duration_hours": row.MinimumBookingDurationHours,
			"entry_instructions":             row.EntryInstructions,
			"no_overnight_parking":           row.NoOvernightParking,
			"overnight_removal_time":         row.OvernightRemovalTime,
			"requires_call_before_arrival":   row.RequiresCallBeforeArrival,
			"call_before_arrival_minutes":    row.CallBeforeArrivalMinutes,
			"requires_entry_code":            row.RequiresEntryCode,
			"entry_code":                     row.EntryCode,
			updatedAtColumn:                  row.UpdatedAt,
		}).
		Where(sq.Eq{idColumn: row.ID})
}

// translate wraps err with the repository sentinel for its Postgres error
// category, keeping err's text for the logs; other errors are returned as they are.
func translate(err error) error {
	if translated := postgres.TranslatePostgresErr(err); !errors.Is(translated, err) {
		return fmt.Errorf("%w: %w", translated, err)
	}

	return err
}
