// Package postgres reads find-parking's search index: explore_parkings, with
// parking_stats left joined for the review and booking figures.
package postgres

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	"github.com/estmaxime/parkly/services/find-parking/internal/service"
	"github.com/estmaxime/parkly/services/find-parking/internal/service/dto"
)

const (
	// searchPointSQL is the search point. Its two placeholders take the longitude, then the latitude.
	searchPointSQL = "ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography"

	// hourlyPriceSQL is the hourly price the price filters and sort_by=price use: the hourly
	// rate, or the daily rate / 24 when there is none, the rule bookings are priced with. It
	// must stay identical to the expression of idx_explore_parkings_hourly_price (migration
	// 000001), or Postgres can't use that index.
	hourlyPriceSQL = "coalesce(e.hourly_rate, e.daily_rate / 24)"

	// likeEscape is the escape character of LIKE patterns (Postgres's default).
	likeEscape = `\`
)

// SearchRepository runs searches over the index.
type SearchRepository struct {
	db *postgres.DB
}

var _ service.SearchRepository = (*SearchRepository)(nil)

// NewSearchRepository returns a SearchRepository on db.
func NewSearchRepository(db *postgres.DB) *SearchRepository {
	return &SearchRepository{db: db}
}

// Search returns one page of the listings that match q, leaving out those in excluded.
func (r *SearchRepository) Search(ctx context.Context, q dto.SearchQuery, excluded []uuid.UUID) ([]dto.ParkingSummary, error) {
	const op = "postgres.SearchRepository.Search"

	query, args, err := searchBuilder(r.db.Builder, q, excluded).ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: query: %w", op, err)
	}
	defer rows.Close()

	items := make([]dto.ParkingSummary, 0, q.Limit)

	for rows.Next() {
		item, scanErr := scanSummary(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("%s: scan: %w", op, scanErr)
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate: %w", op, err)
	}

	return items, nil
}

// searchBuilder builds the search query: the listings within q.RadiusM of the
// point that match every filter, in q's order, one page of them.
func searchBuilder(b squirrel.StatementBuilderType, q dto.SearchQuery, excluded []uuid.UUID) squirrel.SelectBuilder {
	query := b.
		Select(
			"e.id",
			"e.title",
			"coalesce(e.address, '')",
			"e.latitude",
			"e.longitude",
			"e.spot_type",
			"e.max_vehicle_size",
			"e.hourly_rate",
			"e.daily_rate",
			"e.minimum_booking_duration_hours",
			"case when s.rating_count > 0 then s.rating_avg end AS rating_average",
			"coalesce(s.rating_count, 0)",
			"coalesce(s.easy_access, false)",
			"coalesce(s.safe, false)",
			"coalesce(s.accurate_listing, false)",
			"coalesce(s.great_host, false)",
			"coalesce(s.clean, false)",
			"coalesce(s.total_bookings, 0)",
			"e.cover_photo_id",
		).
		Column("ST_Distance(e.location, "+searchPointSQL+") AS distance_m", q.Longitude, q.Latitude).
		From("explore_parkings e").
		LeftJoin("parking_stats s ON s.parking_id = e.id").
		Where("e.deleted_at IS NULL").
		Where("ST_DWithin(e.location, "+searchPointSQL+", ?)", q.Longitude, q.Latitude, float64(q.RadiusM))

	return withFilters(query, q, excluded).
		OrderBy(searchOrder(q)...).
		Suffix("LIMIT ? OFFSET ?", q.Limit, q.Offset)
}

// withFilters adds the optional filters q sets, and leaves out the excluded
// listings. Each is its own WHERE term, so the query has only those asked for.
func withFilters(query squirrel.SelectBuilder, q dto.SearchQuery, excluded []uuid.UUID) squirrel.SelectBuilder {
	if q.Text != nil {
		pattern := "%" + escapeLike(*q.Text) + "%"
		query = query.Where(squirrel.Or{
			squirrel.ILike{"e.title": pattern},
			squirrel.ILike{"e.description": pattern},
			squirrel.ILike{"e.address": pattern},
		})
	}

	if len(q.SpotTypes) > 0 {
		query = query.Where(squirrel.Eq{"e.spot_type": q.SpotTypes})
	}

	if len(q.VehicleSizes) > 0 {
		query = query.Where(squirrel.Eq{"e.max_vehicle_size": q.VehicleSizes})
	}

	if q.MinHourlyPrice != nil {
		query = query.Where(hourlyPriceSQL+" >= ?", *q.MinHourlyPrice)
	}

	if q.MaxHourlyPrice != nil {
		query = query.Where(hourlyPriceSQL+" <= ?", *q.MaxHourlyPrice)
	}

	if len(excluded) > 0 {
		query = query.Where("e.id <> ALL(?)", excluded)
	}

	return query
}

// searchOrder returns the ORDER BY terms of q. The id comes last, so pages
// don't overlap or skip listings that tie on the sort value.
func searchOrder(q dto.SearchQuery) []string {
	direction := " ASC"
	if q.Desc {
		direction = " DESC"
	}

	var first string

	switch q.SortBy {
	case dto.SortByPrice:
		first = hourlyPriceSQL + direction
	case dto.SortByRating:
		// Listings without reviews come last whichever way the rating is sorted.
		first = "rating_average" + direction + " NULLS LAST"
	case dto.SortByCreatedAt:
		first = "e.created_at" + direction
	default:
		first = "distance_m" + direction
	}

	return []string{first, "e.id"}
}

// escapeLike makes text match literally inside a LIKE pattern: it escapes the
// wildcards % and _, and the escape character itself.
func escapeLike(text string) string {
	return strings.NewReplacer(likeEscape, likeEscape+likeEscape, "%", likeEscape+"%", "_", likeEscape+"_").Replace(text)
}

// scanSummary reads one row of the search query.
func scanSummary(row pgx.Row) (dto.ParkingSummary, error) {
	var (
		item      dto.ParkingSummary
		distanceM float64
	)

	err := row.Scan(
		&item.ID,
		&item.Title,
		&item.Location.Address,
		&item.Location.Latitude,
		&item.Location.Longitude,
		&item.SpotType,
		&item.MaxVehicleSize,
		&item.Rate.HourlyRate,
		&item.Rate.DailyRate,
		&item.Rate.MinimumBookingDurationHours,
		&item.RatingAverage,
		&item.RatingCount,
		&item.Perks.EasyAccess,
		&item.Perks.Safe,
		&item.Perks.AccurateListing,
		&item.Perks.GreatHost,
		&item.Perks.Clean,
		&item.TotalBookings,
		&item.CoverPhotoID,
		&distanceM,
	)
	if err != nil {
		return dto.ParkingSummary{}, fmt.Errorf("scan search row: %w", err)
	}

	item.DistanceM = int(math.Round(distanceM))

	return item, nil
}
