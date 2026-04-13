create extension if not exists "pgcrypto";
create extension if not exists "postgis";

create type user_role as enum ('admin', 'parking_owner', 'normal_user');
create type message_status as enum ('sent', 'delivered', 'read');
create type spot_type as enum ('driveway', 'garage', 'street');
create type vehicle_size as enum ('compact', 'suv', 'van');
create type booking_status as enum ('pending', 'active', 'completed', 'cancelled');
create type payment_status as enum ('pending', 'paid', 'failed', 'refunded', 'cancelled');

create table if not exists photos
(
    id           uuid primary key     default gen_random_uuid(),
    storage_key  text        not null unique,
    content_type text        not null,
    created_at   timestamptz not null default now(),
    deleted_at   timestamptz
);

create table users
(
    id                 uuid primary key                  default gen_random_uuid(),
    email              text                     not null unique,
    password           text,
    first_name         text                     not null,
    last_name          text                     not null,
    photo_id           uuid                     references photos (id) on delete set null,
    role               user_role                not null default 'normal_user',
    stripe_customer_id varchar(255) unique,
    created_at         timestamp with time zone not null default now(),
    updated_at         timestamp with time zone not null default now(),
    deleted_at         timestamp with time zone
);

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
    constraint message_edited_timestamp check (
        (is_edited = false and edited_at is null) or
        (is_edited = true and edited_at is not null)
        )
);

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
    constraint at_least_one_rate check (hourly_rate is not null or daily_rate is not null)
);

create table if not exists parking_photos
(
    id         uuid primary key default gen_random_uuid(),
    parking_id uuid    not null references parkings (id) on delete cascade,
    photo_id   uuid    not null references photos (id) on delete restrict,
    is_cover   boolean not null default false,
    sort_order integer not null default 0,
    unique (parking_id, sort_order)
);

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
    deleted_at       timestamp with time zone,
    constraint one_review_per_user_per_parking unique (user_id, parking_id)
);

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
    constraint booking_end_after_start check (end_time > start_time)
);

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

create table oauth_providers
(
    id               uuid primary key                  default gen_random_uuid(),
    user_id          uuid                     not null references users (id) on delete cascade,
    provider         text                     not null,
    provider_user_id text                     not null,
    created_at       timestamp with time zone not null default now(),
    constraint oauth_provider_unique unique (provider, provider_user_id)
);

create table parking_sessions
(
    id                       uuid primary key,
    user_id                  uuid           references users (id),
    parking_id               uuid,
    status                   payment_status default 'pending',
    stripe_payment_intent_id varchar(255),
    price_cents              int            not null,
    created_at               timestamp with time zone default now()
);

create table processed_stripe_events
(
    stripe_event_id varchar(255) primary key,
    event_type      varchar(255) not null,
    processed_at    timestamp with time zone default now()
);

-- indexes
create index idx_parkings_location on parkings using GIST (location_point);
create index index_conversations_user1 on conversations (user1_id);
create index index_conversations_user2 on conversations (user2_id);
create index index_messages_conversation_sent on messages (conversation_id, sent_at);
create index index_messages_sender on messages (sender_id);
create index index_parking_owner on parkings (owner_id);
create index index_parking_photos_parking on parking_photos (parking_id);
create index if not exists idx_parking_photos_photo on parking_photos (photo_id);
create index if not exists idx_photos_not_deleted on photos (id) where deleted_at is null;
create index index_reviews_parking on reviews (parking_id);
create index index_reviews_user on reviews (user_id);
create index index_bookings_parking on bookings (parking_id);
create index index_bookings_user on bookings (user_id);
create index index_bookings_status on bookings (status);
create index index_bookings_times on bookings (start_time, end_time);
create index index_sessions_user on sessions (user_id);
create index index_sessions_hash on sessions (token_hash);
create index index_sessions_user_device on sessions (user_id, device_id);
create index index_oauth_providers_user on oauth_providers (user_id);
create unique index if not exists uq_parking_cover_active
    on parking_photos (parking_id)
    where (is_cover = true);

-- functions & triggers
create or replace function delete_conversation_if_both_deleted()
    returns trigger as $$
begin
    if NEW.deleted_at_user1 is not null and NEW.deleted_at_user2 is not null then
        delete from conversations where id = NEW.id;
    end if;

    return NEW;
end;
$$ language plpgsql;

create trigger trigger_cleanup_conversations
    after update of deleted_at_user1, deleted_at_user2
    on conversations
    for each row
execute function delete_conversation_if_both_deleted();
