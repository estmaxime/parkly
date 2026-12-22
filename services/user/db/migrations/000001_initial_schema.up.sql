-- UUID ids are v7 and made by the service. They have no default, so an insert that forgets one fails.

-- enums
create type user_role as enum ('admin', 'parking_owner', 'normal_user');

-- trigger for updated_at
create or replace function set_updated_at() returns trigger as
$$
begin
    new.updated_at = now();
    return new;
end;
$$ language plpgsql;

-- users
-- The avatar replaces the monolith's photo_id and its photos row: the storage key and content type are kept here,
-- set or cleared together. The Stripe customer id belongs to booking-payment and is not kept here.
create table users
(
    id                  uuid primary key,
    email               text                     not null,
    password            text,
    first_name          text                     not null,
    last_name           text                     not null,
    avatar_storage_key  text,
    avatar_content_type text,
    role                user_role                not null default 'normal_user',
    created_at          timestamp with time zone not null default now(),
    updated_at          timestamp with time zone not null default now(),
    deleted_at          timestamp with time zone,
    constraint users_email_not_empty check (length(email) > 0),
    constraint users_first_name_not_empty check (length(first_name) > 0),
    constraint users_last_name_not_empty check (length(last_name) > 0),
    constraint users_avatar_storage_key_not_empty check (avatar_storage_key is null or length(avatar_storage_key) > 0),
    constraint users_avatar_content_type_not_empty check (avatar_content_type is null or length(avatar_content_type) > 0),
    constraint users_avatar_together check (
        (avatar_storage_key is null and avatar_content_type is null) or
        (avatar_storage_key is not null and avatar_content_type is not null)
        )
);
create unique index idx_users_email on users (email)
    where deleted_at is null;
create trigger trigger_users_updated_at
    before update
    on users
    for each row
execute function set_updated_at();

-- sessions (refresh tokens)
create table sessions
(
    id         uuid primary key,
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
    id               uuid primary key,
    user_id          uuid                     not null references users (id) on delete cascade,
    provider         text                     not null,
    provider_user_id text                     not null,
    created_at       timestamp with time zone not null default now(),

    constraint oauth_provider_account_unique unique (provider, provider_user_id),
    constraint oauth_user_provider_unique unique (user_id, provider)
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
