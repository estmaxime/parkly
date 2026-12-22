-- extensions
create extension if not exists "postgis";

-- UUID ids are v7 and made by the service. They have no default, so an insert that forgets one fails.

-- enums
create type spot_type as enum ('driveway', 'garage', 'street', 'electric_vehicle');
create type vehicle_size as enum ('compact', 'suv', 'van');

-- trigger for updated_at
create or replace function set_updated_at() returns trigger as
$$
begin
    new.updated_at = now();
    return new;
end;
$$ language plpgsql;

-- photos
create table if not exists photos
(
    id           uuid primary key,
    storage_key  text        not null,
    content_type text        not null,
    created_at   timestamptz not null default now(),
    deleted_at   timestamptz,
    constraint photos_storage_key_not_empty check (length(storage_key) > 0),
    constraint photos_content_type_not_empty check (length(content_type) > 0)
);
create unique index idx_photos_storage_key on photos (storage_key)
    where deleted_at is null;

-- parkings
-- owner_id is a user service id, with no foreign key: it is checked over gRPC when the listing is created,
-- and a "user deleted" event replaces the monolith's on delete cascade.
create table parkings
(
    id                             uuid primary key,
    owner_id                       uuid                     not null,
    title                          text                     not null,
    description                    text,
    address                        text,
    latitude                       numeric(10, 7),
    longitude                      numeric(10, 7),
    spot_type                      spot_type                not null,
    max_vehicle_size               vehicle_size             not null,
    hourly_rate                    numeric(10, 2),
    daily_rate                     numeric(10, 2),
    minimum_booking_duration_hours integer                  not null default 1 check (minimum_booking_duration_hours >= 1),
    entry_instructions             text,
    no_overnight_parking           boolean                  not null default false,
    overnight_removal_time         time,
    requires_call_before_arrival   boolean                  not null default false,
    call_before_arrival_minutes    integer,
    requires_entry_code            boolean                  not null default false,
    entry_code                     text,
    location_point                 geometry(Point, 4326) generated always as (
        case
            when longitude is not null and latitude is not null
                then ST_SetSRID(ST_MakePoint(longitude::double precision, latitude::double precision), 4326)
            end
        ) stored,
    created_at                     timestamp with time zone not null default now(),
    updated_at                     timestamp with time zone not null default now(),
    deleted_at                     timestamp with time zone,

    -- constraints
    constraint parkings_title_not_empty check (length(title) > 0),
    constraint parkings_at_least_one_rate check (hourly_rate is not null or daily_rate is not null),
    constraint parkings_rates_non_negative check (
        (hourly_rate is null or hourly_rate >= 0) and
        (daily_rate is null or daily_rate >= 0)
        ),
    constraint parkings_latitude_valid check (latitude is null or latitude between -90 and 90),
    constraint parkings_longitude_valid check (longitude is null or longitude between -180 and 180),
    constraint parkings_lat_lng_together check (
        (latitude is null and longitude is null) or
        (latitude is not null and longitude is not null)
        ),
    constraint parkings_overnight_removal_consistency check (
        no_overnight_parking = false or overnight_removal_time is not null
        ),
    constraint parkings_call_before_consistency check (
        requires_call_before_arrival = false or
        (call_before_arrival_minutes is not null and call_before_arrival_minutes > 0)
        ),
    constraint parkings_entry_code_consistency check (
        requires_entry_code = false or
        (entry_code is not null and length(entry_code) > 0)
        )
);
create index idx_parkings_location on parkings using GIST (location_point)
    where deleted_at is null;
create index index_parking_owner on parkings (owner_id, created_at desc)
    where deleted_at is null;
create trigger trigger_parkings_updated_at
    before update
    on parkings
    for each row
execute function set_updated_at();

-- parking_photos
create table if not exists parking_photos
(
    id         uuid primary key,
    parking_id uuid    not null references parkings (id) on delete cascade,
    photo_id   uuid    not null references photos (id) on delete restrict,
    is_cover   boolean not null default false,
    sort_order integer not null default 0 check (sort_order >= 0),
    -- Deferrable lets a reorder swap sort_orders in one transaction without intermediate conflicts.
    constraint parking_photos_order_unique unique (parking_id, sort_order) deferrable initially immediate
);
create index index_parking_photos_parking on parking_photos (parking_id);
create index if not exists idx_parking_photos_photo on parking_photos (photo_id);
create unique index if not exists uq_parking_cover_active
    on parking_photos (parking_id)
    where (is_cover = true);

-- reviews
-- user_id is a user service id, with no foreign key (see parkings.owner_id).
create table reviews
(
    id               uuid primary key,
    parking_id       uuid                     not null references parkings (id) on delete cascade,
    user_id          uuid                     not null,
    rating           integer                  not null check (rating >= 1 and rating <= 5),
    review_text      varchar(2000),
    easy_access      boolean                  not null default false,
    safe             boolean                  not null default false,
    accurate_listing boolean                  not null default false,
    great_host       boolean                  not null default false,
    clean            boolean                  not null default false,
    created_at       timestamp with time zone not null default now(),
    updated_at       timestamp with time zone not null default now(),
    deleted_at       timestamp with time zone
);
create unique index uq_reviews_user_parking on reviews (user_id, parking_id)
    where deleted_at is null;
create index index_reviews_parking on reviews (parking_id)
    where deleted_at is null;
create trigger trigger_reviews_updated_at
    before update
    on reviews
    for each row
execute function set_updated_at();

-- parking_booking_counts
-- How many bookings each listing has had, for Parking.total_bookings. Bookings
-- live in booking-payment, which will keep this up to date through events. It
-- is a table of its own so a new count doesn't touch parkings.updated_at.
create table parking_booking_counts
(
    parking_id     uuid primary key references parkings (id) on delete cascade,
    total_bookings integer                  not null default 0 check (total_bookings >= 0),
    updated_at     timestamp with time zone not null default now()
);

-- outbox: events saved in the transaction of the change they are about, until shared/outbox has sent them to Kafka
-- traceparent is the trace the change was made in (W3C traceparent), so that sending and handling its event
-- show up in the same trace. Null for an event saved outside a trace.
create table outbox
(
    id          bigint generated always as identity primary key,
    event_id    uuid                     not null,
    topic       text                     not null,
    key         text                     not null,
    request_id  uuid,
    payload     bytea                    not null,
    created_at  timestamp with time zone not null default now(),
    traceparent text
);
