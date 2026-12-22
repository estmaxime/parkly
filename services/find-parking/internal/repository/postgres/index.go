package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	"github.com/estmaxime/parkly/services/find-parking/internal/service"
	"github.com/estmaxime/parkly/services/find-parking/internal/service/dto"
)

const (
	// saveListingSQL leaves deleted_at alone, so a listing that was deleted stays out of search
	// even if one of its earlier events is delivered again.
	saveListingSQL = `
	INSERT INTO explore_parkings (
		id, title, description, address, location, cover_photo_id, spot_type, max_vehicle_size,
		hourly_rate, daily_rate, minimum_booking_duration_hours, created_at, updated_at
	)
	VALUES ($1, $2, $3, $4, ST_SetSRID(ST_MakePoint($5, $6), 4326)::geography, $7, $8, $9, $10, $11, $12, $13, $14)
	ON CONFLICT (id) DO UPDATE SET
		title                          = excluded.title,
		description                    = excluded.description,
		address                        = excluded.address,
		location                       = excluded.location,
		cover_photo_id                 = excluded.cover_photo_id,
		spot_type                      = excluded.spot_type,
		max_vehicle_size               = excluded.max_vehicle_size,
		hourly_rate                    = excluded.hourly_rate,
		daily_rate                     = excluded.daily_rate,
		minimum_booking_duration_hours = excluded.minimum_booking_duration_hours,
		created_at                     = excluded.created_at,
		updated_at                     = excluded.updated_at`

	deleteListingSQL = `UPDATE explore_parkings SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL`

	// saveRatingSQL and saveBookingCountSQL each write their own columns of a listing's row.
	saveRatingSQL = `
	INSERT INTO parking_stats (
		parking_id, rating_avg, rating_count, easy_access, safe, accurate_listing, great_host, clean
	)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	ON CONFLICT (parking_id) DO UPDATE SET
		rating_avg       = excluded.rating_avg,
		rating_count     = excluded.rating_count,
		easy_access      = excluded.easy_access,
		safe             = excluded.safe,
		accurate_listing = excluded.accurate_listing,
		great_host       = excluded.great_host,
		clean            = excluded.clean,
		updated_at       = now()`

	saveBookingCountSQL = `
	INSERT INTO parking_stats (parking_id, total_bookings)
	VALUES ($1, $2)
	ON CONFLICT (parking_id) DO UPDATE SET total_bookings = excluded.total_bookings, updated_at = now()`
)

// IndexRepository writes the search index.
type IndexRepository struct {
	db *postgres.DB
}

var _ service.IndexRepository = (*IndexRepository)(nil)

// NewIndexRepository returns an IndexRepository on db.
func NewIndexRepository(db *postgres.DB) *IndexRepository {
	return &IndexRepository{db: db}
}

// SaveListing adds the listing or replaces its fields. It never brings a deleted one back.
func (r *IndexRepository) SaveListing(ctx context.Context, listing dto.Listing) error {
	return r.exec(ctx, "save listing", saveListingSQL,
		listing.ID, listing.Title, listing.Description,
		listing.Location.Address, listing.Location.Longitude, listing.Location.Latitude,
		listing.CoverPhotoID, listing.SpotType, listing.MaxVehicleSize,
		listing.Rate.HourlyRate, listing.Rate.DailyRate, listing.Rate.MinimumBookingDurationHours,
		listing.CreatedAt, listing.UpdatedAt,
	)
}

// DeleteListing takes a listing out of search for good. An unknown one is ignored.
func (r *IndexRepository) DeleteListing(ctx context.Context, id uuid.UUID) error {
	return r.exec(ctx, "delete listing", deleteListingSQL, id)
}

// SaveRating stores a listing's rating.
func (r *IndexRepository) SaveRating(ctx context.Context, parkingID uuid.UUID, rating dto.Rating) error {
	return r.exec(ctx, "save rating", saveRatingSQL,
		parkingID, rating.Average, rating.Count,
		rating.Perks.EasyAccess, rating.Perks.Safe, rating.Perks.AccurateListing, rating.Perks.GreatHost, rating.Perks.Clean,
	)
}

// SaveBookingCount stores how many bookings a listing has had.
func (r *IndexRepository) SaveBookingCount(ctx context.Context, parkingID uuid.UUID, total int) error {
	return r.exec(ctx, "save booking count", saveBookingCountSQL, parkingID, total)
}

// exec runs a write of the listing with the id in args[0].
func (r *IndexRepository) exec(ctx context.Context, what, query string, args ...any) error {
	_, err := r.db.Exec(ctx, query, args...)
	if err == nil {
		return nil
	}

	if translated := postgres.TranslatePostgresErr(err); !errors.Is(err, translated) {
		return fmt.Errorf("%s %v: %w: %w", what, args[0], translated, err)
	}

	return fmt.Errorf("%s %v: %w", what, args[0], err)
}
