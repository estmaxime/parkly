drop index if exists index_bookings_active_overlap;
drop index if exists index_parking_location_point_gist;

alter table parking
    drop column if exists location_point;

alter table parking
    drop column if exists published_at;
