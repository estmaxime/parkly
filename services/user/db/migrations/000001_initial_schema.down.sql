-- triggers & functions
drop trigger if exists trigger_users_updated_at on users;

drop function if exists set_updated_at();

-- tables (CASCADE drops dependent indices, constraints, and FKs)
drop table if exists outbox cascade;
drop table if exists oauth_providers cascade;
drop table if exists sessions cascade;
drop table if exists users cascade;

-- enums
drop type if exists user_role;
