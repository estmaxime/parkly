-- extensions
create extension if not exists "postgis";

-- enums (same values as parking-operation's)
create type spot_type as enum ('driveway', 'garage', 'street', 'electric_vehicle');
create type vehicle_size as enum ('compact', 'suv', 'van');

-- explore_parkings: the search index over parking-operation's listings, one row per listing with a location.
-- Only the consumer of parking-operation's listing events writes it.
-- id, created_at and updated_at are copied from the listing. A listing's events arrive in the order they happened,
-- so each upsert simply replaces the row: after a redelivery the last event is applied last again.
-- A deleted listing (by its owner, an admin, or because the owner's account was deleted) keeps its row with
-- deleted_at set, and search leaves it out. Upserts never clear deleted_at, so a late or replayed listing event
-- can't bring a deleted listing back onto the map.
-- location is geography so that ST_DWithin and ST_Distance in meters use the GIST index directly.
-- latitude and longitude are generated from it: they always match the point, and only location is written.
create table explore_parkings
(
    id                             uuid primary key,
    title                          text                     not null,
    description                    text,
    address                        text,
    location                       geography(Point, 4326)   not null,
    latitude                       double precision         generated always as (ST_Y(location::geometry)) stored,
    longitude                      double precision         generated always as (ST_X(location::geometry)) stored,
    cover_photo_id                 uuid,
    spot_type                      spot_type                not null,
    max_vehicle_size               vehicle_size             not null,
    hourly_rate                    numeric(10, 2),
    daily_rate                     numeric(10, 2),
    minimum_booking_duration_hours integer                  not null check (minimum_booking_duration_hours >= 1),
    created_at                     timestamp with time zone not null,
    updated_at                     timestamp with time zone not null,
    deleted_at                     timestamp with time zone,

    constraint explore_parkings_title_not_empty check (length(title) > 0),
    constraint explore_parkings_at_least_one_rate check (hourly_rate is not null or daily_rate is not null),
    constraint explore_parkings_rates_non_negative check (
        (hourly_rate is null or hourly_rate >= 0) and
        (daily_rate is null or daily_rate >= 0)
        )
);
-- Partial: every search filters on deleted_at is null, and nothing else reads these indexes.
create index idx_explore_parkings_location on explore_parkings using gist (location)
    where deleted_at is null;
-- The hourly price the price filters and sort_by=price use: the hourly rate, or the daily rate / 24 when there is
-- none, the rule bookings are priced with. Search must use this exact expression (hourlyPriceSQL in
-- internal/repository/postgres/search.go), or Postgres can't match it to this index.
create index idx_explore_parkings_hourly_price on explore_parkings ((coalesce(hourly_rate, daily_rate / 24)))
    where deleted_at is null;
create index idx_explore_parkings_created_at on explore_parkings (created_at)
    where deleted_at is null;

-- parking_stats: the review and booking figures shown in explore results, one row per listing.
-- parking-operation sends the recomputed review aggregate (rating and the five review perks) after every review
-- change, and booking-payment sends the recomputed booking count after every booking change. Both carry absolute
-- values keyed by parking_id, so a redelivered event writes the same value again.
-- No foreign key to explore_parkings: these events come on other topics and can arrive before the listing's own.
-- Explore results left join it and read a missing row as zeros and false.
create table parking_stats
(
    parking_id       uuid primary key,
    rating_avg       numeric(3, 2)            not null default 0,
    rating_count     integer                  not null default 0,
    easy_access      boolean                  not null default false,
    safe             boolean                  not null default false,
    accurate_listing boolean                  not null default false,
    great_host       boolean                  not null default false,
    clean            boolean                  not null default false,
    total_bookings   integer                  not null default 0,
    updated_at       timestamp with time zone not null default now(),

    constraint parking_stats_rating_avg_range check (rating_avg between 0 and 5),
    constraint parking_stats_rating_count_non_negative check (rating_count >= 0),
    constraint parking_stats_total_bookings_non_negative check (total_bookings >= 0)
);
