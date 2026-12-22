package postgres_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/pashagolub/pgxmock/v3"

	"github.com/estmaxime/parkly/services/shared/storage/postgres"

	"github.com/estmaxime/parkly/services/find-parking/internal/domain/entity"
	pgrepo "github.com/estmaxime/parkly/services/find-parking/internal/repository/postgres"
	"github.com/estmaxime/parkly/services/find-parking/internal/service/dto"
)

const (
	lat = 50.4501
	lng = 30.5234

	// selectSQL is everything up to the WHERE clause, the same for every search.
	selectSQL = "SELECT e.id, e.title, coalesce(e.address, ''), e.latitude, e.longitude, e.spot_type, e.max_vehicle_size, " +
		"e.hourly_rate, e.daily_rate, e.minimum_booking_duration_hours, " +
		"case when s.rating_count > 0 then s.rating_avg end AS rating_average, coalesce(s.rating_count, 0), " +
		"coalesce(s.easy_access, false), coalesce(s.safe, false), coalesce(s.accurate_listing, false), " +
		"coalesce(s.great_host, false), coalesce(s.clean, false), coalesce(s.total_bookings, 0), e.cover_photo_id, " +
		"ST_Distance(e.location, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography) AS distance_m " +
		"FROM explore_parkings e LEFT JOIN parking_stats s ON s.parking_id = e.id " +
		"WHERE e.deleted_at IS NULL AND ST_DWithin(e.location, ST_SetSRID(ST_MakePoint($3, $4), 4326)::geography, $5)"

	hourlyPrice = "coalesce(e.hourly_rate, e.daily_rate / 24)"
)

var columns = []string{
	"id", "title", "address", "latitude", "longitude", "spot_type", "max_vehicle_size",
	"hourly_rate", "daily_rate", "minimum_booking_duration_hours", "rating_average", "rating_count",
	"easy_access", "safe", "accurate_listing", "great_host", "clean", "total_bookings", "cover_photo_id", "distance_m",
}

// inOrder matches when the query contains every line of the expected SQL, in order.
func inOrder(expectedSQL, actualSQL string) error {
	rest := actualSQL

	for _, fragment := range strings.Split(expectedSQL, "\n") {
		i := strings.Index(rest, fragment)
		if i < 0 {
			return fmt.Errorf("query %q has no %q after the previous fragments", actualSQL, fragment)
		}

		rest = rest[i+len(fragment):]
	}

	return nil
}

func newRepo(t *testing.T, matcher pgxmock.QueryMatcher) (*pgrepo.SearchRepository, pgxmock.PgxPoolIface) {
	t.Helper()

	mock, err := pgxmock.NewPool(pgxmock.QueryMatcherOption(matcher))
	if err != nil {
		t.Fatalf("pgxmock: %v", err)
	}

	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
	})

	db := &postgres.DB{Pool: mock, Builder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)}

	return pgrepo.NewSearchRepository(db), mock
}

// baseQuery is a search with only a point and the spec's defaults.
func baseQuery() dto.SearchQuery {
	return dto.SearchQuery{
		Latitude: lat, Longitude: lng, RadiusM: 1200,
		SortBy: dto.SortByDistance, Limit: 20, Offset: 0,
	}
}

// pointArgs are the first five arguments of every search: the point for the
// distance, the point for ST_DWithin, and the radius.
func pointArgs(radius float64) []any {
	return []any{lng, lat, lng, lat, radius}
}

func args(groups ...[]any) []any {
	var out []any
	for _, group := range groups {
		out = append(out, group...)
	}

	return out
}

func ptr[T any](v T) *T { return &v }

func TestSearchDefaults(t *testing.T) {
	t.Parallel()

	repo, mock := newRepo(t, pgxmock.QueryMatcherEqual)
	mock.ExpectQuery(selectSQL + " ORDER BY distance_m ASC, e.id LIMIT $6 OFFSET $7").
		WithArgs(args(pointArgs(1200), []any{20, 0})...).
		WillReturnRows(pgxmock.NewRows(columns))

	items, err := repo.Search(t.Context(), baseQuery(), nil)
	if err != nil || items == nil || len(items) != 0 {
		t.Fatalf("expected an empty, non-nil page, got %v, %v", items, err)
	}
}

func TestSearchFilters(t *testing.T) {
	t.Parallel()

	excluded := []uuid.UUID{uuid.New(), uuid.New()}

	tests := []struct {
		name     string
		edit     func(q *dto.SearchQuery)
		excluded []uuid.UUID
		where    string
		args     []any
	}{
		{
			name:  "free text in the title, description or address",
			edit:  func(q *dto.SearchQuery) { q.Text = ptr("garage") },
			where: "(e.title ILIKE $6 OR e.description ILIKE $7 OR e.address ILIKE $8)",
			args:  []any{"%garage%", "%garage%", "%garage%"},
		},
		{
			name:  "free text matches LIKE wildcards literally",
			edit:  func(q *dto.SearchQuery) { q.Text = ptr(`100%_a\b`) },
			where: "(e.title ILIKE $6 OR e.description ILIKE $7 OR e.address ILIKE $8)",
			args:  []any{`%100\%\_a\\b%`, `%100\%\_a\\b%`, `%100\%\_a\\b%`},
		},
		{
			name: "spot types",
			edit: func(q *dto.SearchQuery) {
				q.SpotTypes = []entity.SpotType{entity.SpotTypeGarage, entity.SpotTypeStreet}
			},
			where: "e.spot_type IN ($6,$7)",
			args:  []any{entity.SpotTypeGarage, entity.SpotTypeStreet},
		},
		{
			name:  "vehicle sizes",
			edit:  func(q *dto.SearchQuery) { q.VehicleSizes = []entity.VehicleSize{entity.VehicleSizeVan} },
			where: "e.max_vehicle_size IN ($6)",
			args:  []any{entity.VehicleSizeVan},
		},
		{
			name:  "lowest hourly price",
			edit:  func(q *dto.SearchQuery) { q.MinHourlyPrice = ptr(1.5) },
			where: hourlyPrice + " >= $6",
			args:  []any{1.5},
		},
		{
			name:  "highest hourly price",
			edit:  func(q *dto.SearchQuery) { q.MaxHourlyPrice = ptr(4.0) },
			where: hourlyPrice + " <= $6",
			args:  []any{4.0},
		},
		{
			name:     "booked listings",
			edit:     func(*dto.SearchQuery) {},
			excluded: excluded,
			where:    "e.id <> ALL($6)",
			args:     []any{excluded},
		},
		{
			name:  "radius",
			edit:  func(q *dto.SearchQuery) { q.RadiusM = 50000 },
			where: "",
			args:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			q := baseQuery()
			tt.edit(&q)

			radius := float64(q.RadiusM)
			next := 6 + len(tt.args)

			where := selectSQL
			if tt.where != "" {
				where += " AND " + tt.where
			}

			repo, mock := newRepo(t, pgxmock.QueryMatcherEqual)
			mock.ExpectQuery(where + fmt.Sprintf(" ORDER BY distance_m ASC, e.id LIMIT $%d OFFSET $%d", next, next+1)).
				WithArgs(args(pointArgs(radius), tt.args, []any{20, 0})...).
				WillReturnRows(pgxmock.NewRows(columns))

			if _, err := repo.Search(t.Context(), q, tt.excluded); err != nil {
				t.Fatalf("Search: %v", err)
			}
		})
	}
}

func TestSearchAllFiltersTogether(t *testing.T) {
	t.Parallel()

	booked := uuid.New()

	q := baseQuery()
	q.Text = ptr("kyiv")
	q.SpotTypes = []entity.SpotType{entity.SpotTypeDriveway}
	q.VehicleSizes = []entity.VehicleSize{entity.VehicleSizeCompact, entity.VehicleSizeSUV}
	q.MinHourlyPrice, q.MaxHourlyPrice = ptr(1.0), ptr(3.0)
	q.SortBy, q.Desc, q.Limit, q.Offset = dto.SortByPrice, true, 5, 10

	repo, mock := newRepo(t, pgxmock.QueryMatcherFunc(inOrder))
	mock.ExpectQuery(strings.Join([]string{
		"WHERE e.deleted_at IS NULL AND ST_DWithin(",
		" AND (e.title ILIKE $6 OR e.description ILIKE $7 OR e.address ILIKE $8)",
		" AND e.spot_type IN ($9)",
		" AND e.max_vehicle_size IN ($10,$11)",
		" AND " + hourlyPrice + " >= $12",
		" AND " + hourlyPrice + " <= $13",
		" AND e.id <> ALL($14)",
		" ORDER BY " + hourlyPrice + " DESC, e.id LIMIT $15 OFFSET $16",
	}, "\n")).
		WithArgs(args(pointArgs(1200), []any{
			"%kyiv%", "%kyiv%", "%kyiv%", entity.SpotTypeDriveway, entity.VehicleSizeCompact, entity.VehicleSizeSUV,
			1.0, 3.0,
			[]uuid.UUID{booked},
			5, 10,
		})...).
		WillReturnRows(pgxmock.NewRows(columns))

	if _, err := repo.Search(t.Context(), q, []uuid.UUID{booked}); err != nil {
		t.Fatalf("Search: %v", err)
	}
}

func TestSearchOrder(t *testing.T) {
	t.Parallel()

	tests := []struct {
		sortBy dto.SortField
		desc   bool
		order  string
	}{
		{dto.SortByDistance, false, "distance_m ASC, e.id"},
		{dto.SortByDistance, true, "distance_m DESC, e.id"},
		{dto.SortByPrice, false, hourlyPrice + " ASC, e.id"},
		{dto.SortByPrice, true, hourlyPrice + " DESC, e.id"},
		{dto.SortByRating, false, "rating_average ASC NULLS LAST, e.id"},
		{dto.SortByRating, true, "rating_average DESC NULLS LAST, e.id"},
		{dto.SortByCreatedAt, false, "e.created_at ASC, e.id"},
		{dto.SortByCreatedAt, true, "e.created_at DESC, e.id"},
		{"", false, "distance_m ASC, e.id"},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%q desc=%v", tt.sortBy, tt.desc), func(t *testing.T) {
			t.Parallel()

			q := baseQuery()
			q.SortBy, q.Desc = tt.sortBy, tt.desc

			repo, mock := newRepo(t, pgxmock.QueryMatcherEqual)
			mock.ExpectQuery(selectSQL + " ORDER BY " + tt.order + " LIMIT $6 OFFSET $7").
				WithArgs(args(pointArgs(1200), []any{20, 0})...).
				WillReturnRows(pgxmock.NewRows(columns))

			if _, err := repo.Search(t.Context(), q, nil); err != nil {
				t.Fatalf("Search: %v", err)
			}
		})
	}
}

func TestSearchReadsRows(t *testing.T) {
	t.Parallel()

	first, second, photo := uuid.New(), uuid.New(), uuid.New()

	repo, mock := newRepo(t, pgxmock.QueryMatcherFunc(inOrder))
	mock.ExpectQuery("FROM explore_parkings e").
		WithArgs(args(pointArgs(1200), []any{20, 0})...).
		WillReturnRows(pgxmock.NewRows(columns).
			AddRow(first, "Khreshchatyk garage", "22 Khreshchatyk St, Kyiv", 50.4505, 30.524,
				entity.SpotTypeGarage, entity.VehicleSizeSUV, ptr(3.5), ptr(20.0), 2, ptr(4.6), 12,
				true, true, false, false, true, 37, &photo, 59.6).
			AddRow(second, "Opera street spot", "", 50.4467, 30.5135,
				entity.SpotTypeStreet, entity.VehicleSizeCompact, nil, ptr(24.0), 1, nil, 0,
				false, false, false, false, false, 0, nil, 797.4))

	items, err := repo.Search(t.Context(), baseQuery(), nil)
	if err != nil || len(items) != 2 {
		t.Fatalf("got %v, %v", items, err)
	}

	got := items[0]
	if got.ID != first || got.Title != "Khreshchatyk garage" || got.Location.Address != "22 Khreshchatyk St, Kyiv" ||
		got.Location.Latitude != 50.4505 || got.Location.Longitude != 30.524 ||
		got.SpotType != entity.SpotTypeGarage || got.MaxVehicleSize != entity.VehicleSizeSUV ||
		*got.Rate.HourlyRate != 3.5 || *got.Rate.DailyRate != 20 || got.Rate.MinimumBookingDurationHours != 2 ||
		*got.RatingAverage != 4.6 || got.RatingCount != 12 || got.TotalBookings != 37 ||
		got.Perks != (entity.ParkingPerks{EasyAccess: true, Safe: true, AccurateListing: false, GreatHost: false, Clean: true}) ||
		*got.CoverPhotoID != photo || got.DistanceM != 60 {
		t.Fatalf("first row read wrong: %+v", got)
	}

	got = items[1]
	if got.ID != second || got.Rate.HourlyRate != nil || *got.Rate.DailyRate != 24 || got.RatingAverage != nil ||
		got.CoverPhotoID != nil || got.DistanceM != 797 {
		t.Fatalf("second row read wrong: %+v", got)
	}
}

func TestSearchQueryFails(t *testing.T) {
	t.Parallel()

	cause := errors.New("connection reset")

	repo, mock := newRepo(t, pgxmock.QueryMatcherFunc(inOrder))
	mock.ExpectQuery("FROM explore_parkings e").
		WithArgs(args(pointArgs(1200), []any{20, 0})...).
		WillReturnError(cause)

	if _, err := repo.Search(t.Context(), baseQuery(), nil); !errors.Is(err, cause) {
		t.Fatalf("expected the cause to be wrapped, got %v", err)
	}
}
