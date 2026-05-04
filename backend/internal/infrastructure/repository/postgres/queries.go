package postgres

const (
	GetFullParkingQuery = `
	WITH total_bookings AS (
    SELECT parking_id, COUNT(*) AS count
    FROM bookings
    WHERE deleted_at IS NULL AND status != 'cancelled'
    GROUP BY parking_id
	),
	rating_agg AS (
		SELECT parking_id, AVG(rating) AS avg_rating, COUNT(*) AS review_count
		FROM reviews
		WHERE deleted_at IS NULL
		GROUP BY parking_id
	)
	SELECT
		p.id, p.owner_id, u.first_name, u.last_name, u.photo_id, p.title, p.description, p.address, p.latitude, p.longitude,
		p.spot_type, p.max_vehicle_size, p.hourly_rate, p.daily_rate,
		p.minimum_booking_duration_hours, p.entry_instructions,
		p.no_overnight_parking, p.overnight_removal_time,
		p.requires_call_before_arrival, p.call_before_arrival_minutes,
		p.requires_entry_code, p.entry_code, p.created_at, p.updated_at,
		COALESCE(tb.count, 0)        AS total_bookings_count,
		COALESCE(ra.avg_rating, 0)   AS avg_rating,
		COALESCE(ra.review_count, 0) AS review_count
	FROM parkings p
	LEFT JOIN total_bookings tb ON p.id = tb.parking_id
	LEFT JOIN rating_agg     ra ON p.id = ra.parking_id
	INNER JOIN users u ON u.id = p.owner_id AND u.deleted_at IS NULL
	WHERE p.id = $1 AND p.deleted_at IS NULL`

	ListOwnerFullParkingQuery = `
	WITH total_bookings AS (
	    SELECT parking_id, COUNT(*) AS count
	    FROM bookings
	    WHERE deleted_at IS NULL AND status != 'cancelled'
	    GROUP BY parking_id
	),
	rating_agg AS (
	    SELECT parking_id, AVG(rating) AS avg_rating, COUNT(*) AS review_count
	    FROM reviews
	    WHERE deleted_at IS NULL
	    GROUP BY parking_id
	)
	SELECT
	    p.id, p.owner_id, u.first_name, u.last_name, u.photo_id, p.title, p.description, p.address, p.latitude, p.longitude,
	    p.spot_type, p.max_vehicle_size, p.hourly_rate, p.daily_rate,
	    p.minimum_booking_duration_hours, p.entry_instructions,
	    p.no_overnight_parking, p.overnight_removal_time,
	    p.requires_call_before_arrival, p.call_before_arrival_minutes,
	    p.requires_entry_code, p.entry_code, p.created_at, p.updated_at,
	    COALESCE(tb.count, 0)        AS total_bookings_count,
	    COALESCE(ra.avg_rating, 0)   AS avg_rating,
	    COALESCE(ra.review_count, 0) AS review_count
	FROM parkings p
	LEFT JOIN total_bookings tb ON p.id = tb.parking_id
	LEFT JOIN rating_agg     ra ON p.id = ra.parking_id
	INNER JOIN users u ON u.id = p.owner_id AND u.deleted_at IS NULL
	WHERE p.owner_id = $1 AND p.deleted_at IS NULL
	ORDER BY p.created_at DESC
	LIMIT $2 OFFSET $3`

	BulkUpdateParkingPhotosQuery = `
        UPDATE parking_photos AS t
        SET is_cover   = v.is_cover,
            sort_order = v.sort_order
        FROM (
            SELECT * FROM unnest($1::uuid[], $2::bool[], $3::int[])
            AS u(id, is_cover, sort_order)
        ) AS v
        WHERE t.id = v.id
    `
)
