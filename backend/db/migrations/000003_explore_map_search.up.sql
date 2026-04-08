create extension if not exists postgis;

alter table parking
    add column if not exists published_at timestamp with time zone;

alter table parking
    add column if not exists location_point geometry(Point, 4326) generated always as (
        case
            when longitude is not null and latitude is not null
                then ST_SetSRID(ST_MakePoint(longitude::double precision, latitude::double precision), 4326)
            else null
        end
    ) stored;

create index if not exists index_parking_location_point_gist
    on parking using gist(location_point);

create index if not exists index_bookings_active_overlap
    on bookings(parking_id, start_time, end_time)
    where (deleted_at is null and status in ('pending', 'active'));
