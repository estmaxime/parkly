package postgres

const (
	// parkingSelect reads a listing's columns (dto.Parking.ColumnDest order), its
	// booking count and its review stats. The booking count is kept up to date
	// from booking-payment's events; the average is NULL while there are no reviews.
	parkingSelect = `
	SELECT
		p.id, p.owner_id, p.title, p.description, p.address, p.latitude, p.longitude,
		p.spot_type, p.max_vehicle_size, p.hourly_rate, p.daily_rate,
		p.minimum_booking_duration_hours, p.entry_instructions,
		p.no_overnight_parking, p.overnight_removal_time,
		p.requires_call_before_arrival, p.call_before_arrival_minutes,
		p.requires_entry_code, p.entry_code, p.created_at, p.updated_at,
		COALESCE(bs.total_bookings, 0) AS total_bookings,
		ra.avg_rating,
		ra.review_count
	FROM parkings p
	LEFT JOIN parking_booking_counts bs ON bs.parking_id = p.id
	CROSS JOIN LATERAL (
		SELECT ROUND(AVG(r.rating)::numeric, 2)::float8 AS avg_rating, COUNT(*)::int AS review_count
		FROM reviews r
		WHERE r.parking_id = p.id AND r.deleted_at IS NULL
	) ra`

	getParkingQuery = parkingSelect + `
	WHERE p.id = $1 AND p.deleted_at IS NULL`

	listOwnerParkingsQuery = parkingSelect + `
	WHERE p.owner_id = $1 AND p.deleted_at IS NULL
	ORDER BY p.created_at DESC, p.id DESC
	LIMIT $2 OFFSET $3`

	// lockParkingQuery reads a listing's columns and locks its row until the
	// transaction ends, so concurrent partial updates apply one after the other.
	lockParkingQuery = `
	SELECT
		id, owner_id, title, description, address, latitude, longitude,
		spot_type, max_vehicle_size, hourly_rate, daily_rate,
		minimum_booking_duration_hours, entry_instructions,
		no_overnight_parking, overnight_removal_time,
		requires_call_before_arrival, call_before_arrival_minutes,
		requires_entry_code, entry_code, created_at, updated_at
	FROM parkings
	WHERE id = $1 AND deleted_at IS NULL
	FOR UPDATE`

	// setBookingCountQuery selects the listing first, so an unknown one inserts nothing
	// instead of breaking the foreign key.
	setBookingCountQuery = `
	INSERT INTO parking_booking_counts (parking_id, total_bookings)
	SELECT id, $2 FROM parkings WHERE id = $1
	ON CONFLICT (parking_id) DO UPDATE
	SET total_bookings = excluded.total_bookings, updated_at = now()`

	// ratingQuery always returns one row, all zero and false without reviews.
	ratingQuery = `
	SELECT
		COALESCE(ROUND(AVG(rating)::numeric, 2), 0)::float8, COUNT(*)::int,
		COALESCE(BOOL_OR(easy_access), false), COALESCE(BOOL_OR(safe), false),
		COALESCE(BOOL_OR(accurate_listing), false), COALESCE(BOOL_OR(great_host), false),
		COALESCE(BOOL_OR(clean), false)
	FROM reviews
	WHERE parking_id = $1 AND deleted_at IS NULL`

	bulkUpdateParkingPhotosQuery = `
	UPDATE parking_photos AS t
	SET is_cover   = v.is_cover,
	    sort_order = v.sort_order
	FROM (
		SELECT u.id, u.is_cover, u.sort_order FROM unnest($1::uuid[], $2::bool[], $3::int[])
		AS u(id, is_cover, sort_order)
	) AS v
	WHERE t.id = v.id`

	parkingPhotoSelect = `parking_photos.id, parking_photos.parking_id, photos.id, photos.storage_key, ` +
		`photos.content_type, photos.created_at, parking_photos.is_cover, parking_photos.sort_order`
)
