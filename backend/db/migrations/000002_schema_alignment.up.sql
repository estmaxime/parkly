alter table users
    add column if not exists deleted_at timestamp with time zone;

alter table parking
    add column if not exists deleted_at timestamp with time zone;

alter table reviews
    add column if not exists deleted_at timestamp with time zone;

alter table bookings
    add column if not exists deleted_at timestamp with time zone;

do $$
begin
    if exists (
        select 1
        from information_schema.tables
        where table_schema = 'public' and table_name = 'refresh_tokens'
    ) and not exists (
        select 1
        from information_schema.tables
        where table_schema = 'public' and table_name = 'sessions'
    ) then
        alter table refresh_tokens rename to sessions;
    end if;
end
$$;

do $$
begin
    if exists (
        select 1
        from information_schema.tables
        where table_schema = 'public' and table_name = 'oauth_accounts'
    ) and not exists (
        select 1
        from information_schema.tables
        where table_schema = 'public' and table_name = 'oauth_providers'
    ) then
        alter table oauth_accounts rename to oauth_providers;
    end if;
end
$$;
