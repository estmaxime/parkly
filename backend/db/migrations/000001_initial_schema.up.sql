
create index index_parking_owner on parking(owner_id);
    parking_id uuid not null references parking(id) on delete restrict,
    parking_id uuid not null references parking(id) on delete cascade,
    sort_order integer not null default 0
    parking_id uuid not null references parking(id) on delete cascade,
    image bytea not null,
create table parking (
    avatar bytea,
create type message_status as enum ('sent', 'delivered', 'read');
create type spot_type as enum ('driveway', 'garage', 'street');
create type vehicle_size as enum ('compact', 'suv', 'van');
create type booking_status as enum ('pending', 'active', 'completed', 'cancelled');
create type payment_status as enum ('pending', 'paid', 'failed', 'refunded');

create table users
(
    id         uuid primary key                  default gen_random_uuid(),
    email      text                     not null unique,
    password   text,
    first_name text                     not null,
    last_name  text                     not null,
    photo_id   uuid                     references photos (id) on delete set null,
    role       user_role                not null default 'normal_user',
    created_at timestamp with time zone not null default now(),
    updated_at timestamp with time zone not null default now(),
    deleted_at timestamp with time zone
);

create table conversations
(
    id         uuid primary key                  default gen_random_uuid(),
    user1_id   uuid                     not null references users (id) on delete cascade,
    user2_id   uuid                     not null references users (id) on delete cascade,
    created_at timestamp with time zone not null default now(),
    updated_at timestamp with time zone not null default now(),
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
    entry_code                     varchar(4),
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

create table if not exists photos
(
    id           uuid primary key     default gen_random_uuid(),
    storage_key  text        not null unique,
    public_url   text,
    content_type text        not null,
    uploaded_by  uuid        references users (id) on delete set null,
    created_at   timestamptz not null default now(),
    deleted_at   timestamptz
);

create table if not exists parking_photos
(
    id         uuid primary key default gen_random_uuid(),
    parking_id uuid    not null references parkings (id) on delete cascade,
    photo_id   uuid    NOT NULL REFERENCES photos (id) ON DELETE RESTRICT,
    is_cover   boolean NOT NULL DEFAULT false,
    sort_order integer NOT NULL DEFAULT 0,
    UNIQUE (parking_id, sort_order)
);

CREATE INDEX IF NOT EXISTS idx_parking_photos_parking ON parking_photos (parking_id);
CREATE INDEX IF NOT EXISTS idx_parking_photos_photo ON parking_photos (photo_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_parking_cover
    ON parking_photos (parking_id)
    WHERE (is_cover = true);

CREATE INDEX IF NOT EXISTS idx_photos_not_deleted ON photos (id) WHERE deleted_at IS NULL;

CREATE TABLE orders
(
    id                         uuid PRIMARY KEY,
    user_id                    uuid        NOT NULL,
    amount_cents               bigint      NOT NULL,
    currency                   text        NOT NULL,
    status                     text        NOT NULL,
    stripe_customer_id         text,
    stripe_checkout_session_id text,
    stripe_payment_intent_id   text,
    paid_at                    timestamptz,
    created_at                 timestamptz NOT NULL DEFAULT now(),
    updated_at                 timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX ON orders (stripe_payment_intent_id);
CREATE INDEX ON orders (stripe_checkout_session_id);

CREATE TABLE stripe_events
(
    id           text PRIMARY KEY,
    type         text        NOT NULL,
    payload      jsonb       NOT NULL,
    received_at  timestamptz NOT NULL DEFAULT now(),
    processed_at timestamptz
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

create index idx_parkings_location on parkings using GIST (location_point);
create index index_conversations_user1 on conversations (user1_id);
create index index_conversations_user2 on conversations (user2_id);
create index index_messages_conversation_sent on messages (conversation_id, sent_at);
create index index_messages_sender on messages (sender_id);
create unique index index_parking_photos_one_cover on parking_photos (parking_id) where (is_cover = true);
create index index_parking_owner on parkings (owner_id);
create index index_parking_photos_parking on parking_photos (parking_id);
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
