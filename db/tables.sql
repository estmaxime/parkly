create type user_role as enum ('admin', 'parking_owner', 'normal_user');
create type message_status as enum ('sent', 'delivered', 'read');
create type spot_type as enum ('driveway', 'garage', 'street');
create type vehicle_size as enum ('compact', 'suv', 'van');
create type booking_status as enum ('pending', 'active', 'completed', 'cancelled');

create table users (
    id uuid primary key default gen_random_uuid(),
    email text not null unique,
    password text,
    first_name text not null,
    last_name text not null,
    avatar bytea,
    role user_role not null default 'normal_user',
    created_at timestamp with time zone not null default now(),
    updated_at timestamp with time zone not null default now(),
    deleted_at timestamp with time zone,
    search_vector tsvector generated always as (
    to_tsvector('english', coalesce(first_name, '') || ' ' || coalesce(last_name, '') || ' ' || coalesce(email, ''))
    ) stored
);

create table conversations (
    id uuid primary key default gen_random_uuid(),
    user1_id uuid not null references users(id) on delete cascade,
    user2_id uuid not null references users(id) on delete cascade,
    created_at timestamp with time zone not null default now(),
    updated_at timestamp with time zone not null default now(),
    constraint conversation_users_ordered check (user1_id < user2_id),
    constraint conversation_unique unique (user1_id, user2_id)
);

create table messages (
    id uuid primary key default gen_random_uuid(),
    conversation_id uuid not null references conversations(id) on delete cascade,
    sender_id uuid not null references users(id) on delete cascade,
    content text not null,
    status message_status not null default 'sent',
    sent_at timestamp with time zone not null default now(),
    is_edited boolean not null default false,
    edited_at timestamp with time zone,
    deleted_at timestamp with time zone,
    constraint message_edited_timestamp check (
        (is_edited = false and edited_at is null) or
        (is_edited = true and edited_at is not null)
    )
);

create table parking (
    id uuid primary key default gen_random_uuid(),
    owner_id uuid not null references users(id) on delete cascade,
    title text not null,
    description text,
    address text,
    latitude numeric(10, 7),
    longitude numeric(10, 7),
    spot_type spot_type not null,
    max_vehicle_size vehicle_size not null,
    hourly_rate numeric(10, 2),
    daily_rate numeric(10, 2),
    minimum_booking_duration_hours integer not null default 1 check (minimum_booking_duration_hours >= 1),
    rating numeric(2, 1) check (rating is null or (rating >= 0 and rating <= 5)),
    total_bookings integer not null default 0 check (total_bookings >= 0),
    entry_instructions text,
    no_overnight_parking boolean not null default false,
    overnight_removal_time time,
    requires_call_before_arrival boolean not null default false,
    call_before_arrival_minutes integer,
    requires_entry_code boolean not null default false,
    entry_code varchar(4),
    created_at timestamp with time zone not null default now(),
    updated_at timestamp with time zone not null default now(),
    published_at timestamp with time zone,
    location_point geometry(Point, 4326) generated always as (
        case
            when longitude is not null and latitude is not null
                then ST_SetSRID(ST_MakePoint(longitude::double precision, latitude::double precision), 4326)
            else null
        end
    ) stored,
    deleted_at timestamp with time zone,
    constraint at_least_one_rate check (hourly_rate is not null or daily_rate is not null)
);

create table parking_photos (
    id uuid primary key default gen_random_uuid(),
    parking_id uuid not null references parking(id) on delete cascade,
    image bytea not null,
    is_cover boolean not null default false,
    sort_order integer not null default 0
);

create table reviews (
    id uuid primary key default gen_random_uuid(),
    parking_id uuid not null references parking(id) on delete cascade,
    user_id uuid not null references users(id) on delete cascade,
    rating integer not null check (rating >= 1 and rating <= 5),
    review_text varchar(500),
    easy_access boolean not null default false,
    safe boolean not null default false,
    accurate_listing boolean not null default false,
    great_host boolean not null default false,
    clean boolean not null default false,
    created_at timestamp with time zone not null default now(),
    updated_at timestamp with time zone not null default now(),
    deleted_at timestamp with time zone,
    constraint one_review_per_user_per_parking unique (user_id, parking_id)
);

create table bookings (
    id uuid primary key default gen_random_uuid(),
    parking_id uuid not null references parking(id) on delete restrict,
    user_id uuid not null references users(id) on delete cascade,
    status booking_status not null default 'pending',
    start_time timestamp with time zone not null,
    end_time timestamp with time zone not null,
    gate_code varchar(10),
    parking_instructions text,
    total_price numeric(10, 2) not null check (total_price >= 0),
    created_at timestamp with time zone not null default now(),
    updated_at timestamp with time zone not null default now(),
    deleted_at timestamp with time zone,
    constraint booking_end_after_start check (end_time > start_time)
);

create table sessions (
    id uuid primary key default gen_random_uuid(),
    user_id uuid not null references users(id) on delete cascade,
    token_hash text not null unique,
    device_id text not null default '',
    expires_at timestamp with time zone not null,
    created_at timestamp with time zone not null default now(),
    revoked boolean not null default false
);

create table oauth_providers (
    id uuid primary key default gen_random_uuid(),
    user_id uuid not null references users(id) on delete cascade,
    provider text not null,
    provider_user_id text not null,
    created_at timestamp with time zone not null default now(),
    constraint oauth_provider_unique unique (provider, provider_user_id)
);

create index users_search_idx on users using GIN (search_vector);
create index index_conversations_user1 on conversations(user1_id);
create index index_conversations_user2 on conversations(user2_id);
create index index_messages_conversation_sent on messages(conversation_id, sent_at);
create index index_messages_sender on messages(sender_id);
create unique index index_parking_photos_one_cover on parking_photos(parking_id) where (is_cover = true);
create index index_parking_owner on parking(owner_id);
create index index_parking_location_point_gist on parking using GIST(location_point);
create index index_parking_photos_parking on parking_photos(parking_id);
create index index_reviews_parking on reviews(parking_id);
create index index_reviews_user on reviews(user_id);
create index index_bookings_parking on bookings(parking_id);
create index index_bookings_active_overlap
    on bookings(parking_id, start_time, end_time)
    where (deleted_at is null and status in ('pending', 'active'));
create index index_bookings_user on bookings(user_id);
create index index_bookings_status on bookings(status);
create index index_bookings_times on bookings(start_time, end_time);
create index index_sessions_user on sessions(user_id);
create index index_sessions_hash on sessions(token_hash);
create index index_sessions_user_device on sessions(user_id, device_id);
create index index_oauth_providers_user on oauth_providers(user_id);
