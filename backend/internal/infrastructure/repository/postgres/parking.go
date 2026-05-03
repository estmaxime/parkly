package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	appdto "github.com/PureTeamLead/parkly/internal/application/dto"

	sq "github.com/Masterminds/squirrel"
	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/errs"
	"github.com/PureTeamLead/parkly/internal/infrastructure/repository/postgres/dto"
	"github.com/PureTeamLead/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
)

type ParkingRepository struct {
	db *postgres.DB
}

func NewParkingRepository(db *postgres.DB) *ParkingRepository {
	return &ParkingRepository{db: db}
}

func (r *ParkingRepository) CreateParking(ctx context.Context, parking *aggregate.Parking) error {
	const op = "postgres.(ParkingRepositorysitory).CreateParking"

	parkingDTO := dto.ParkingFromEntity(parking)
	parkingQuery, parkingArgs, err := r.db.Builder.
		Insert(parkingTable).
		Columns(parkingColumns...).
		Values(parkingDTO.Values()...).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build insert parking query: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, parkingQuery, parkingArgs...); err != nil {
		if translated := errs.TranslatePG(err); translated != err {
			return translated
		}
		return fmt.Errorf("%s: insert parking %s: %w", op, parking.ID, err)
	}

	return nil
}

func (r *ParkingRepository) GetParkingByID(ctx context.Context, id uuid.UUID) (*appdto.Parking, error) {
	const op = "postgres.(ParkingRepositorysitory).GetParkingByID"

	row := r.db.QueryRow(ctx, GetFullParkingQuery, id)
	parkingDTO, err := scanFullParkingRow(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrParkingNotFound
		}
		return nil, fmt.Errorf("%s: get parking %s: %w", op, id, err)
	}
	return parkingDTO.ToApplication(), nil
}

func (r *ParkingRepository) ListExploreParking(ctx context.Context, filter *appdto.ExploreParkingFilter, limit, offset uint64) ([]*appdto.ExploreParking, error) {
	const op = "postgres.(ParkingRepositorysitory).ListExploreParkings"

	query, args, err := listExploreBuilder(r.db.Builder, filter, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("%s: build list explore parkings query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: list explore parkings: %w", op, err)
	}
	defer rows.Close()

	out := make([]*appdto.ExploreParking, 0)
	for rows.Next() {
		parkingDTO, scanErr := scanExploreParkingRow(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("%s: scan parking: %w", op, scanErr)
		}
		domainExploreParking, err := parkingDTO.ToApplication()
		if err != nil {
			return nil, fmt.Errorf("%s: convert to application dto: %w", op, err)
		}
		out = append(out, domainExploreParking)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate explore parkings: %w", op, err)
	}
	return out, nil
}

func (r *ParkingRepository) ListParking(ctx context.Context, ownerID uuid.UUID, limit, offset uint64) ([]*appdto.Parking, error) {
	const op = "postgres.(ParkingRepositorysitory).ListParkings"

	rows, err := r.db.Query(ctx, ListOwnerFullParkingQuery, ownerID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("%s: list parkings: %w", op, err)
	}
	defer rows.Close()

	out := make([]*appdto.Parking, 0)
	for rows.Next() {
		parkingDTO, scanErr := scanFullParkingRow(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("%s: scan parking: %w", op, scanErr)
		}
		out = append(out, parkingDTO.ToApplication())
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate parkings: %w", op, err)
	}
	return out, nil
}

func (r *ParkingRepository) CountParkings(ctx context.Context) (int64, error) {
	const op = "postgres.(ParkingRepositorysitory).CountParkings"

	query, args, err := r.db.Builder.
		Select("COUNT(*)").
		From(parkingTable).
		Where(sq.Expr(deletedAtColumn + " IS NULL")).
		ToSql()
	if err != nil {
		return 0, fmt.Errorf("%s: build query: %w", op, err)
	}

	var count int64
	err = r.db.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("%s: execute query: %w", op, err)
	}

	return count, nil
}

func (r *ParkingRepository) UpdateParking(ctx context.Context, parking *aggregate.Parking) error {
	const op = "postgres.(ParkingRepositorysitory).UpdateParking"
	parkingDTO := dto.ParkingFromEntity(parking)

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
		Set("updated_at", parkingDTO.UpdatedAt).
		Where(sq.Eq{"id": parkingDTO.ID}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	_, err = r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *ParkingRepository) DeleteParkingByOwner(ctx context.Context, ownerID uuid.UUID) error {
	const op = "postgres.(ParkingRepositorysitory).DeleteParkingByOwner"
	query, args, err := r.db.Builder.
		Update(parkingTable).
		Set("deleted_at", time.Now()).
		Where(sq.And{sq.Eq{"owner_id": ownerID}, sq.Expr("deleted_at IS NULL")}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: query init: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: delete parkings by owner %s: %w", op, ownerID, err)
	}
	return nil
}

func (r *ParkingRepository) DeleteParking(ctx context.Context, id uuid.UUID) error {
	const op = "postgres.(ParkingRepositorysitory).DeleteParking"
	query, args, err := r.db.Builder.
		Update(parkingTable).
		Set("deleted_at", time.Now()).
		Where(sq.And{sq.Eq{"id": id}, sq.Expr("deleted_at IS NULL")}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: query init: %w", op, err)
	}

	if _, err = r.db.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: delete parking: %w", op, err)
	}
	return nil
}

func listBuilder(filter *appdto.ExploreParkingFilter, limit, offset uint64, columns ...string) (string, []any, error) {
	query := "ORDER BY "
	args := make([]any, 0)
	if filter != nil && filter.SortBy != "" {
		switch filter.SortBy {
		case "price":
			query += "hourly_rate"
		case "distance":
			var err error
			query, args, err = sq.Expr("ORDER BY ST_Distance(location_point::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography)", filter.Lng, filter.Lat).ToSql()
			if err != nil {
				return "", nil, fmt.Errorf("build distance order by: %w", err)
			}
		default:
			query += "created_at"
		}
	}

	if filter != nil && filter.SortBy != "" {
		if filter.Desc {
			query += " DESC"
		} else {
			query += " ASC"
		}
	}

	where := buildListFilter(filter)

	builder := sq.Select(columns...).
		From(parkingTable).
		Where(where).
		Where(sq.Eq{deletedAtColumn: nil}).
		Suffix(query, args...)

	if limit > 0 {
		builder = builder.Limit(limit)
	}
	if offset > 0 {
		builder = builder.Offset(offset)
	}
	return builder.ToSql()
}

func listExploreBuilder(builder sq.StatementBuilderType, filter *appdto.ExploreParkingFilter, limit, offset uint64) (string, []any, error) {
	if filter == nil {
		filter = &appdto.ExploreParkingFilter{}
	}

	base := builder.
		Select(
			"p.id",
			"p.owner_id",
			"p.title",
			"p.description",
			"p.address",
			"p.latitude AS lat",
			"p.longitude AS lng",
			"p.hourly_rate",
			"p.daily_rate",
			"p.minimum_booking_duration_hours",
			"p.max_vehicle_size",
			"p.spot_type",
			"p.created_at",
			"p.location_point",
		).
		Column("COALESCE(ST_Distance(p.location_point::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography), 0) AS distance_m", filter.Lng, filter.Lat).
		From("parkings p").
		Where(sq.Expr("p.deleted_at IS NULL"))

	orderBy := "e.created_at"
	if filter.SortBy != "" {
		switch filter.SortBy {
		case "price":
			orderBy = "e.hourly_rate"
		case "distance":
			orderBy = "e.distance_m"
		default:
			orderBy = "e.created_at"
		}
	}

	if filter.Desc {
		orderBy += " DESC"
	} else {
		orderBy += " ASC"
	}

	filteredParkings := builder.
		Select(
			"e.id",
			"e.title",
			"e.address",
			"e.lat",
			"e.lng",
			"e.hourly_rate",
			"e.daily_rate",
			"e.minimum_booking_duration_hours",
			"e.distance_m",
		).
		FromSelect(base, "e").
		Where(buildListFilter(filter)).
		OrderBy(orderBy)

	if limit > 0 {
		filteredParkings = filteredParkings.Limit(limit)
	}
	if offset > 0 {
		filteredParkings = filteredParkings.Offset(offset)
	}

	photoJoin := "LATERAL (SELECT pp.id FROM parking_photos pp INNER JOIN photos ph ON ph.id = pp.photo_id AND ph.deleted_at IS NULL WHERE pp.parking_id = fp.id ORDER BY pp.is_cover DESC, pp.sort_order ASC, pp.id ASC LIMIT 1) pp_cover ON true"
	reviewsJoin := "(SELECT parking_id, AVG(rating)::numeric(10,2) AS avg_rating, COUNT(*)::int AS ratings_count, bool_or(easy_access) as easy_access, bool_or(safe) as safe, bool_or(accurate_listing) as accurate_listing, bool_or(great_host) as great_host, bool_or(clean) as clean FROM reviews WHERE deleted_at IS NULL GROUP BY parking_id) r ON r.parking_id = fp.id"
	bookingsJoin := "(SELECT parking_id, COUNT(*)::int AS total_bookings FROM bookings WHERE deleted_at IS NULL GROUP BY parking_id) b ON b.parking_id = fp.id"

	qBase := builder.
		Select(
			"fp.id",
			"fp.title",
			"fp.address",
			"fp.lat",
			"fp.lng",
			"fp.hourly_rate",
			"fp.daily_rate",
			"fp.minimum_booking_duration_hours",
			"fp.distance_m",
			"pp_cover.id::text AS cover_photo_id",
			"COALESCE(r.avg_rating, 0) AS avg_rating",
			"COALESCE(r.ratings_count, 0) AS ratings_count",
			"COALESCE(b.total_bookings, 0) AS total_bookings",
			"COALESCE(r.easy_access, false) AS easy_access",
			"COALESCE(r.safe, false) AS safe",
			"COALESCE(r.accurate_listing, false) AS accurate_listing",
			"COALESCE(r.great_host, false) AS great_host",
			"COALESCE(r.clean, false) AS clean",
		).
		FromSelect(filteredParkings, "fp").
		LeftJoin(reviewsJoin).
		LeftJoin(bookingsJoin)

	return qBase.LeftJoin(photoJoin).ToSql()
}

func buildListFilter(filter *appdto.ExploreParkingFilter) sq.And {
	where := sq.And{}
	if filter == nil {
		return where
	}

	if filter.OwnerID != nil {
		where = append(where, sq.Eq{"owner_id": *filter.OwnerID})
	}

	if filter.Query != nil {
		where = append(where, sq.Or{
			sq.ILike{"title": "%" + *filter.Query + "%"},
			sq.ILike{"address": "%" + *filter.Query + "%"},
			sq.ILike{"description": "%" + *filter.Query + "%"},
		})
	}

	if filter.PriceMin != nil {
		where = append(where, sq.GtOrEq{"hourly_rate": *filter.PriceMin})
	}

	if filter.PriceMax != nil {
		where = append(where, sq.LtOrEq{"hourly_rate": *filter.PriceMax})
	}

	if filter.SpotType != nil {
		where = append(where, sq.Eq{"spot_type": filter.SpotType})
	}

	if filter.VehicleType != nil {
		where = append(where, sq.Eq{"max_vehicle_size": filter.VehicleType})
	}

	if filter.RadiusM != nil {
		where = append(where, sq.Expr("ST_DWithin(location_point::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?)",
			filter.Lng, filter.Lat, *filter.RadiusM))
	}

	if len(filter.ExcludedParkingIDs) > 0 {
		where = append(where, sq.NotEq{"id": filter.ExcludedParkingIDs})
	}

	return where
}

type parkingScanner interface {
	Scan(dest ...any) error
}

func scanExploreParkingRow(s parkingScanner) (*dto.ExploreParking, error) {
	parkingDTO := &dto.ExploreParking{}
	err := s.Scan(
		&parkingDTO.ID,
		&parkingDTO.Title,
		&parkingDTO.Address,
		&parkingDTO.Lat,
		&parkingDTO.Lng,
		&parkingDTO.HourlyRate,
		&parkingDTO.DailyRate,
		&parkingDTO.MinimumBookingHours,
		&parkingDTO.DistanceM,
		&parkingDTO.CoverPhotoID,
		&parkingDTO.AvgRating,
		&parkingDTO.RatingsCount,
		&parkingDTO.TotalBookings,
		&parkingDTO.EasyAccess,
		&parkingDTO.Safe,
		&parkingDTO.AccurateListing,
		&parkingDTO.GreatHost,
		&parkingDTO.Clean,
	)
	if err != nil {
		return nil, err
	}
	return parkingDTO, nil
}

func scanFullParkingRow(s parkingScanner) (*dto.Parking, error) {
	parkingDTO := &dto.Parking{}
	err := s.Scan(
		&parkingDTO.ID,
		&parkingDTO.OwnerID,
		&parkingDTO.OwnerFirstName,
		&parkingDTO.OwnerLastName,
		&parkingDTO.OwnerPhotoID,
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
		&parkingDTO.TotalBookings,
		&parkingDTO.RatingAvg,
		&parkingDTO.RatingCount,
	)
	if err != nil {
		return nil, err
	}
	return parkingDTO, nil
}
