CREATE UNIQUE INDEX IF NOT EXISTS uq_parking_cover_active
    ON parking_photos (parking_id)
    WHERE (is_cover = true);

