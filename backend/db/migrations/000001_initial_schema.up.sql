-- extensions
create extension if not exists "pgcrypto";
create extension if not exists "postgis";
-- btree_gist enables UUID equality inside EXCLUDE USING gist constraints (bookings overlap prevention).
create extension if not exists "btree_gist";

-- enums
create type user_role as enum ('admin', 'parking_owner', 'normal_user');
create type message_status as enum ('sent', 'delivered', 'read');
create type spot_type as enum ('driveway', 'garage', 'street', 'electric_vehicle');
create type vehicle_size as enum ('compact', 'suv', 'van');
create type booking_status as enum ('pending', 'active', 'completed', 'cancelled', 'rejected');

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
    id           uuid primary key     default gen_random_uuid(),
    storage_key  text        not null,
    content_type text        not null,
    created_at   timestamptz not null default now(),
    deleted_at   timestamptz,
    constraint photos_storage_key_not_empty check (length(storage_key) > 0),
    constraint photos_content_type_not_empty check (length(content_type) > 0)
);
create unique index idx_photos_storage_key on photos (storage_key)
    where deleted_at is null;

-- users
create table users
(
    id         uuid primary key                  default gen_random_uuid(),
    email      text                     not null,
    password   text,
    first_name text                     not null,
    last_name  text                     not null,
    photo_id   uuid                     references photos (id) on delete set null,
    role       user_role                not null default 'normal_user',
    created_at timestamp with time zone not null default now(),
    updated_at timestamp with time zone not null default now(),
    deleted_at timestamp with time zone,
    constraint users_email_not_empty check (length(email) > 0),
    constraint users_first_name_not_empty check (length(first_name) > 0),
    constraint users_last_name_not_empty check (length(last_name) > 0)
);
create unique index idx_users_email on users (email)
    where deleted_at is null;
create trigger trigger_users_updated_at
    before update
    on users
    for each row
execute function set_updated_at();

-- conversations
create table conversations
(
    id               uuid primary key                  default gen_random_uuid(),
    user1_id         uuid                     not null references users (id) on delete cascade,
    user2_id         uuid                     not null references users (id) on delete cascade,
    created_at       timestamp with time zone not null default now(),
    updated_at       timestamp with time zone not null default now(),
    deleted_at_user1 timestamp with time zone,
    deleted_at_user2 timestamp with time zone,
    constraint conversation_users_ordered check (user1_id < user2_id),
    constraint conversation_unique unique (user1_id, user2_id)
);
create index index_conversations_user1 on conversations (user1_id)
    where deleted_at_user1 is null;
create index index_conversations_user2 on conversations (user2_id)
    where deleted_at_user2 is null;
-- Supports GetByUserID ordering by updated_at desc.
create index index_conversations_updated_at on conversations (updated_at desc);

-- messages
create table messages
(
    id              uuid primary key                  default gen_random_uuid(),
    conversation_id uuid                     not null references conversations (id) on delete cascade,
    sender_id       uuid                     not null references users (id) on delete cascade,
    content         text                     not null,
    status          message_status           not null default 'sent',
    sent_at         timestamp with time zone not null default now(),
    is_edited       boolean                  not null default false,
    edited_at       timestamp with time zone,
    deleted_at      timestamp with time zone,
    constraint message_content_not_empty check (length(content) > 0),
    constraint message_edited_timestamp check (
        (is_edited = false and edited_at is null) or
        (is_edited = true and edited_at is not null)
        )
);
create index index_messages_conversation_sent on messages (conversation_id, sent_at desc)
    where deleted_at is null;

-- parkings
create table parkings
(
    id                             uuid primary key                  default gen_random_uuid(),
    owner_id                       uuid                     not null references users (id) on delete cascade,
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
    id         uuid primary key default gen_random_uuid(),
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
create table reviews
(
    id               uuid primary key                  default gen_random_uuid(),
    parking_id       uuid                     not null references parkings (id) on delete cascade,
    user_id          uuid                     not null references users (id) on delete cascade,
    rating           integer                  not null check (rating >= 1 and rating <= 5),
    review_text      varchar(500),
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

-- bookings
create table bookings
(
    id                   uuid primary key                  default gen_random_uuid(),
    parking_id           uuid                     not null references parkings (id) on delete restrict,
    user_id              uuid                     not null references users (id) on delete cascade,
    status               booking_status           not null default 'pending',
    start_time           timestamp with time zone not null,
    end_time             timestamp with time zone not null,
    gate_code            varchar(10),
    parking_instructions text,
    total_price          numeric(10, 2)           not null check (total_price >= 0),
    created_at           timestamp with time zone not null default now(),
    updated_at           timestamp with time zone not null default now(),
    deleted_at           timestamp with time zone,
    constraint booking_end_after_start check (end_time > start_time),
    -- Only one active booking may occupy a parking slot at a time.
    -- Multiple pending bookings are allowed; the owner confirms one and the
    -- trigger below rejects the rest.  '[)' = start-inclusive, end-exclusive.
    constraint booking_no_overlap exclude using gist (
        parking_id with =,
        tstzrange(start_time, end_time, '[)') with &&
        ) where (deleted_at is null and status = 'active')
);
create index index_bookings_parking on bookings (parking_id, start_time, end_time)
    where deleted_at is null and status = 'active';
create index index_bookings_user on bookings (user_id, created_at desc)
    where deleted_at is null;
create trigger trigger_bookings_updated_at
    before update
    on bookings
    for each row
execute function set_updated_at();

-- When a booking is confirmed (pending -> active), automatically reject every
-- other pending booking for the same parking whose time window overlaps.
create or replace function reject_overlapping_pending_bookings()
returns trigger as $$
begin
    update bookings
       set status = 'rejected'
     where parking_id = new.parking_id
       and id         != new.id
       and status     = 'pending'
       and deleted_at is null
       and tstzrange(start_time, end_time, '[)') && tstzrange(new.start_time, new.end_time, '[)');
    return null;
end;
$$ language plpgsql;

create trigger trigger_reject_overlapping_bookings
    after update on bookings
    for each row
    when (new.status = 'active' and old.status = 'pending')
    execute function reject_overlapping_pending_bookings();

-- sessions (refresh tokens)
create table sessions
(
    id         uuid primary key                  default gen_random_uuid(),
    user_id    uuid                     not null references users (id) on delete cascade,
    token_hash text                     not null unique,
    device_id  text                     not null default '',
    expires_at timestamp with time zone not null,
    created_at timestamp with time zone not null default now(),
    revoked    boolean                  not null default false
);
create index index_sessions_user_device_active on sessions (user_id, device_id)
    where revoked = false;
create index index_sessions_expires_at on sessions (expires_at)
    where revoked = false;

-- oauth_providers
create table oauth_providers
(
    id               uuid primary key                  default gen_random_uuid(),
    user_id          uuid                     not null references users (id) on delete cascade,
    provider         text                     not null,
    provider_user_id text                     not null,
    created_at       timestamp with time zone not null default now(),

    constraint oauth_provider_account_unique unique (provider, provider_user_id),
    constraint oauth_user_provider_unique unique (user_id, provider)
);

-- trigger for cleaning up conversations when both users have soft-deleted
create or replace function delete_conversation_if_both_deleted()
    returns trigger as
$$
begin
    if new.deleted_at_user1 is not null and new.deleted_at_user2 is not null then
        delete from conversations where id = new.id;
    end if;
    return new;
end;
$$ language plpgsql;

create trigger trigger_cleanup_conversations
    after update of deleted_at_user1, deleted_at_user2
    on conversations
    for each row
execute function delete_conversation_if_both_deleted();
