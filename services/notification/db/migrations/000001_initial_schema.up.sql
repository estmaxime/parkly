-- UUID ids are v7 and made by the service. They have no default, so an insert that forgets one fails.

-- trigger for updated_at
create or replace function set_updated_at() returns trigger as
$$
begin
    new.updated_at = now();
    return new;
end;
$$ language plpgsql;

-- push_tokens
-- user_id is a user service id, with no foreign key: the id comes from the caller's access token,
-- and a "user deleted" event replaces the monolith's on delete cascade.
create table push_tokens
(
    id              uuid primary key,
    user_id         uuid                     not null,
    device_id       text                     not null,
    token           text                     not null,
    provider        text                     not null,
    platform        text                     not null,
    app_version     text,
    enabled         boolean                  not null default true,
    last_seen_at    timestamp with time zone not null default now(),
    last_success_at timestamp with time zone,
    last_failure_at timestamp with time zone,
    failure_count   integer                  not null default 0,
    created_at      timestamp with time zone not null default now(),
    updated_at      timestamp with time zone not null default now(),

    constraint push_tokens_device_id_not_empty check (length(device_id) > 0),
    constraint push_tokens_token_not_empty check (length(token) > 0),
    constraint push_tokens_provider_not_empty check (length(provider) > 0),
    constraint push_tokens_platform_supported check (platform in ('ios', 'android')),
    constraint push_tokens_failure_count_non_negative check (failure_count >= 0),
    constraint push_tokens_user_device_provider_unique unique (user_id, device_id, provider),
    constraint push_tokens_provider_token_unique unique (provider, token)
);

create index index_push_tokens_user_enabled on push_tokens (user_id, enabled);

create trigger trigger_push_tokens_updated_at
    before update
    on push_tokens
    for each row
execute function set_updated_at();

-- processed_events: the events that were handled, because Kafka can deliver one again and a push can't be taken
-- back. Rows older than 8 days are deleted daily: by then no topic with pushes still has the event.
create table processed_events
(
    event_id     uuid primary key,
    processed_at timestamp with time zone not null default now()
);

create index index_processed_events_processed_at on processed_events (processed_at);
