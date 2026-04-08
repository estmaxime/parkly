package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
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

func (r *parkingRepo) ListExploreItems(ctx context.Context, filter appdto.ExploreFilter) ([]appdto.ExploreItem, error) {
	const op = "postgres.(parkingRepository).ListExploreItems"

	where, priceExprSQL, pricingMode, hasPoint := buildListExploreWhere(filter)
	distanceColumn := sq.Expr("0::double precision AS distance_meters")
	if hasPoint {
		distanceColumn = sq.Expr(
			"ST_DistanceSphere(p.location_point::geometry, ST_SetSRID(ST_MakePoint(?, ?), 4326))::double precision AS distance_meters",
			*filter.Lng, *filter.Lat,
		)
	}

	reviewStatsBuilder := r.db.Builder.
		Select(
			"r.parking_id",
			"AVG(r.rating)::double precision AS rating_avg",
			"COUNT(*)::int AS rating_count",
		).
		From(reviewTable + " r").
		Where(sq.Expr("r.deleted_at IS NULL")).
		GroupBy("r.parking_id")

	reviewStatsSQL, reviewStatsArgs, err := reviewStatsBuilder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build review stats query: %w", op, err)
	}

	builder := r.db.Builder.
		Select(
			"p.id",
			"p.title",
			"COALESCE(p.address, '') AS address_short",
			"ST_Y(p.location_point::geometry)::double precision AS lat",
			"ST_X(p.location_point::geometry)::double precision AS lng",
			fmt.Sprintf("%s AS price_from", priceExprSQL),
			"COALESCE(rs.rating_avg, 0)::double precision AS rating_avg",
			"COALESCE(rs.rating_count, 0)::int AS rating_count",
		).
		Column(sq.Expr("?::text AS pricing_mode", pricingMode)).
		Column(distanceColumn).
		Column(sq.Expr("cp.cover_photo_id::text AS cover_photo_id")).
		From("parking p").
		LeftJoin("("+reviewStatsSQL+") rs ON rs.parking_id = p.id", reviewStatsArgs...).
		LeftJoin("LATERAL (" +
			"SELECT pp.id AS cover_photo_id " +
			"FROM parking_photos pp " +
			"WHERE pp.parking_id = p.id " +
			"ORDER BY pp.is_cover DESC, pp.sort_order ASC, pp.id ASC " +
			"LIMIT 1" +
			") cp ON TRUE").
		Where(where).
		OrderBy(exploreListOrderBy(filter.SortBy, hasPoint))

	query, args, err := builder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: execute query: %w", op, err)
	}
	defer rows.Close()

	items := make([]appdto.ExploreItem, 0, 64)
	for rows.Next() {
		var item appdto.ExploreItem
		var coverPhotoID sql.NullString
		if err = rows.Scan(
			&item.ID,
			&item.Title,
			&item.AddressShort,
			&item.Lat,
			&item.Lng,
			&item.PriceFrom,
			&item.RatingAvg,
			&item.RatingCount,
			&item.PricingMode,
			&item.DistanceMeters,
			&coverPhotoID,
		); err != nil {
			return nil, fmt.Errorf("%s: scan row: %w", op, err)
		}

		if coverPhotoID.Valid {
			parsedID, parseErr := uuid.Parse(coverPhotoID.String)
			if parseErr != nil {
				return nil, fmt.Errorf("%s: parse cover photo id %q: %w", op, coverPhotoID.String, parseErr)
			}
			item.CoverPhotoID = &parsedID
		}

		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate rows: %w", op, err)
	}
	return items, nil
}

func (r *parkingRepo) CountMapExploreCandidates(ctx context.Context, filter appdto.MapExploreFilter) (int, error) {
	const op = "postgres.(parkingRepository).CountMapExploreCandidates"

	where, _, _ := buildMapExploreWhere(filter)
	query, args, err := r.db.Builder.
		Select("COUNT(*)").
		From("parking p").
		Where(where).
		ToSql()
	if err != nil {
		return 0, fmt.Errorf("%s: build query: %w", op, err)
	}

	var count int
	if err = r.db.QueryRow(ctx, query, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("%s: execute query: %w", op, err)
	}
	return count, nil
}

func (r *parkingRepo) ListMapExploreSpots(ctx context.Context, filter appdto.MapExploreFilter) ([]appdto.MapSpotItem, error) {
	const op = "postgres.(parkingRepository).ListMapExploreSpots"

	where, priceExprSQL, pricingMode := buildMapExploreWhere(filter)

	reviewStatsBuilder := r.db.Builder.
		Select(
			"r.parking_id",
			"AVG(r.rating)::double precision AS rating_avg",
			"COUNT(*)::int AS rating_count",
		).
		From(reviewTable + " r").
		Where(sq.Expr("r.deleted_at IS NULL")).
		GroupBy("r.parking_id")

	reviewStatsSQL, reviewStatsArgs, err := reviewStatsBuilder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build review stats query: %w", op, err)
	}

	queryBuilder := r.db.Builder.
		Select(
			"p.id",
			"p.title",
			"ST_Y(p.location_point::geometry)::double precision AS lat",
			"ST_X(p.location_point::geometry)::double precision AS lng",
			fmt.Sprintf("%s AS price_from", priceExprSQL),
			"COALESCE(rs.rating_avg, 0)::double precision AS rating_avg",
			"COALESCE(rs.rating_count, 0)::int AS rating_count",
		).
		Column(sq.Expr("?::text AS pricing_mode", pricingMode)).
		Column(sq.Expr("cp.cover_photo_id::text AS cover_photo_id")).
		From("parking p").
		LeftJoin("("+reviewStatsSQL+") rs ON rs.parking_id = p.id", reviewStatsArgs...).
		LeftJoin("LATERAL ("+
			"SELECT pp.id AS cover_photo_id "+
			"FROM parking_photos pp "+
			"WHERE pp.parking_id = p.id "+
			"ORDER BY pp.is_cover DESC, pp.sort_order ASC, pp.id ASC "+
			"LIMIT 1"+
			") cp ON TRUE").
		Where(where).
		OrderBy("price_from ASC", "p.id ASC")

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: execute query: %w", op, err)
	}
	defer rows.Close()

	items := make([]appdto.MapSpotItem, 0, 64)
	for rows.Next() {
		var item appdto.MapSpotItem
		var coverPhotoID sql.NullString
		if err = rows.Scan(
			&item.ID,
			&item.Title,
			&item.Lat,
			&item.Lng,
			&item.PriceFrom,
			&item.RatingAvg,
			&item.RatingCount,
			&item.PricingMode,
			&coverPhotoID,
		); err != nil {
			return nil, fmt.Errorf("%s: scan row: %w", op, err)
		}

		if coverPhotoID.Valid {
			parsedID, parseErr := uuid.Parse(coverPhotoID.String)
			if parseErr != nil {
				return nil, fmt.Errorf("%s: parse cover photo id %q: %w", op, coverPhotoID.String, parseErr)
			}
			item.CoverPhotoID = &parsedID
		}

		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate rows: %w", op, err)
	}
	return items, nil
}

func (r *parkingRepo) ListMapExploreClusters(ctx context.Context, filter appdto.MapExploreFilter, gridSizeMeters int) ([]appdto.MapClusterItem, error) {
	const op = "postgres.(parkingRepository).ListMapExploreClusters"

	where, priceExprSQL, _ := buildMapExploreWhere(filter)

	gridXExpr := fmt.Sprintf("floor(ST_X(ST_Transform(p.location_point, 3857)) / %d)::bigint", gridSizeMeters)
	gridYExpr := fmt.Sprintf("floor(ST_Y(ST_Transform(p.location_point, 3857)) / %d)::bigint", gridSizeMeters)
	clusterIDExpr := fmt.Sprintf("(%s::text || ':' || %s::text) AS cluster_id", gridXExpr, gridYExpr)

	queryBuilder := r.db.Builder.
		Select(
			clusterIDExpr,
			"AVG(ST_Y(p.location_point::geometry))::double precision AS lat",
			"AVG(ST_X(p.location_point::geometry))::double precision AS lng",
			"COUNT(*)::int AS count",
			fmt.Sprintf("MIN(%s)::double precision AS price_from_min", priceExprSQL),
		).
		From("parking p").
		Where(where).
		GroupBy(gridXExpr, gridYExpr).
		OrderBy("count DESC", "cluster_id ASC")

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: execute query: %w", op, err)
	}
	defer rows.Close()

	items := make([]appdto.MapClusterItem, 0, 64)
	for rows.Next() {
		var item appdto.MapClusterItem
		if err = rows.Scan(&item.ClusterID, &item.Lat, &item.Lng, &item.Count, &item.PriceFromMin); err != nil {
			return nil, fmt.Errorf("%s: scan row: %w", op, err)
		}
		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate rows: %w", op, err)
	}
	return items, nil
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
		Set("published_at", parkingDTO.PublishedAt).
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

type publicExploreCommon struct {
	Query       string
	VehicleType string
	SpotType    string
	PriceMin    *float64
	PriceMax    *float64
	PricingMode string
	StartAt     *time.Time
	EndAt       *time.Time
}

func pricingExpr(mode, alias string) string {
	if mode == "day" {
		return fmt.Sprintf("COALESCE(%s.daily_rate, %s.hourly_rate, 0)::double precision", alias, alias)
	}
	return fmt.Sprintf("COALESCE(%s.hourly_rate, %s.daily_rate, 0)::double precision", alias, alias)
}

func buildListExploreWhere(filter appdto.ExploreFilter) (sq.And, string, string, bool) {
	common := publicExploreCommon{
		Query:       filter.Query,
		VehicleType: filter.VehicleType,
		SpotType:    filter.SpotType,
		PriceMin:    filter.PriceMin,
		PriceMax:    filter.PriceMax,
		PricingMode: filter.PricingMode,
		StartAt:     filter.StartAt,
		EndAt:       filter.EndAt,
	}

	where, priceExprSQL, pricingMode := appendCommonExploreConditions(common, "p")
	hasPoint := filter.Lat != nil && filter.Lng != nil
	if hasPoint && filter.RadiusM > 0 {
		where = append(where, sq.Expr(
			"ST_DWithin(p.location_point::geography, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography, ?)",
			*filter.Lng, *filter.Lat, filter.RadiusM,
		))
	}

	return where, priceExprSQL, pricingMode, hasPoint
}

func buildMapExploreWhere(filter appdto.MapExploreFilter) (sq.And, string, string) {
	common := publicExploreCommon{
		Query:       filter.Query,
		VehicleType: filter.VehicleType,
		SpotType:    filter.SpotType,
		PriceMin:    filter.PriceMin,
		PriceMax:    filter.PriceMax,
		PricingMode: filter.PricingMode,
		StartAt:     filter.StartAt,
		EndAt:       filter.EndAt,
	}

	where, priceExprSQL, pricingMode := appendCommonExploreConditions(common, "p")
	where = appendViewportCondition(where, "p", filter.SWLat, filter.SWLng, filter.NELat, filter.NELng)
	return where, priceExprSQL, pricingMode
}

func appendCommonExploreConditions(filter publicExploreCommon, alias string) (sq.And, string, string) {
	where := sq.And{
		sq.Expr(alias + ".deleted_at IS NULL"),
		sq.Expr(alias + ".published_at IS NOT NULL"),
		sq.Expr(alias + ".location_point IS NOT NULL"),
	}

	if query := strings.TrimSpace(filter.Query); query != "" {
		pattern := "%" + query + "%"
		where = append(where, sq.Or{
			sq.ILike{alias + ".title": pattern},
			sq.ILike{alias + ".address": pattern},
		})
	}
	if spotType := strings.TrimSpace(filter.SpotType); spotType != "" {
		where = append(where, sq.Eq{alias + ".spot_type": spotType})
	}
	if vehicleType := strings.TrimSpace(filter.VehicleType); vehicleType != "" {
		where = append(where, sq.Expr(
			"(CASE WHEN "+alias+".max_vehicle_size='compact' THEN 1 WHEN "+alias+".max_vehicle_size='suv' THEN 2 WHEN "+alias+".max_vehicle_size='van' THEN 3 ELSE 0 END) >= "+
				"(CASE WHEN ?='compact' THEN 1 WHEN ?='suv' THEN 2 WHEN ?='van' THEN 3 ELSE 0 END)",
			vehicleType, vehicleType, vehicleType,
		))
	}

	pricingMode := appdto.NormalizePricingMode(filter.PricingMode)
	priceExprSQL := pricingExpr(pricingMode, alias)
	if filter.PriceMin != nil {
		where = append(where, sq.Expr(priceExprSQL+" >= ?", *filter.PriceMin))
	}
	if filter.PriceMax != nil {
		where = append(where, sq.Expr(priceExprSQL+" <= ?", *filter.PriceMax))
	}
	if filter.StartAt != nil && filter.EndAt != nil {
		where = append(where, sq.Expr(
			"NOT EXISTS ("+
				"SELECT 1 FROM bookings b "+
				"WHERE b.parking_id = "+alias+".id "+
				"AND b.deleted_at IS NULL "+
				"AND b.status IN ('pending', 'active') "+
				"AND b.start_time < ? "+
				"AND b.end_time > ?"+
				")",
			*filter.EndAt, *filter.StartAt,
		))
	}

	return where, priceExprSQL, pricingMode
}

func appendViewportCondition(where sq.And, alias string, swLat, swLng, neLat, neLng float64) sq.And {
	if swLng <= neLng {
		return append(where, sq.Expr(
			alias+".location_point && ST_MakeEnvelope(?, ?, ?, ?, 4326)",
			swLng, swLat, neLng, neLat,
		))
	}

	return append(where, sq.Or{
		sq.Expr(alias+".location_point && ST_MakeEnvelope(?, ?, ?, ?, 4326)", swLng, swLat, 180.0, neLat),
		sq.Expr(alias+".location_point && ST_MakeEnvelope(?, ?, ?, ?, 4326)", -180.0, swLat, neLng, neLat),
	})
}

func exploreListOrderBy(sortBy string, hasPoint bool) string {
	switch strings.ToLower(strings.TrimSpace(sortBy)) {
	case "price":
		return "price_from ASC, p.id ASC"
	case "rating":
		return "COALESCE(rs.rating_avg, 0) DESC, p.id ASC"
	case "distance":
		if hasPoint {
			return "distance_meters ASC, p.id ASC"
		}
		return "COALESCE(rs.rating_avg, 0) DESC, p.id ASC"
	default:
		if hasPoint {
			return "distance_meters ASC, p.id ASC"
		}
		return "COALESCE(rs.rating_avg, 0) DESC, p.id ASC"
	}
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
		&parkingDTO.PublishedAt,
		&parkingDTO.CreatedAt,
		&parkingDTO.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return parkingDTO, nil
}
