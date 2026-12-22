-- extensions
create extension if not exists "pgcrypto";
-- btree_gist enables UUID equality inside EXCLUDE USING gist constraints (bookings overlap prevention).
create extension if not exists "btree_gist";

-- enums
create type booking_status as enum ('pending', 'active', 'completed', 'cancelled', 'rejected');
create type payment_status as enum ('pending', 'paid', 'failed', 'refunded', 'cancelled');

-- trigger for updated_at
create or replace function set_updated_at() returns trigger as
$$
begin
    new.updated_at = now();
    return new;
end;
$$ language plpgsql;

-- bookings
-- parking_id is a parking-operation id and user_id a user service id, with no foreign keys: both are checked
-- over gRPC when the booking is created, and "parking deleted" / "user deleted" events replace the monolith's
-- on delete restrict / cascade.
create table bookings
(
    id                   uuid primary key                  default gen_random_uuid(),
    parking_id           uuid                     not null,
    user_id              uuid                     not null,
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
-- Pending bookings of a listing: trigger_reject_overlapping_bookings looks them up on every confirm,
-- and neither index above covers pending rows, so without this one each confirm reads the whole table.
create index index_bookings_parking_pending on bookings (parking_id)
    where deleted_at is null and status = 'pending';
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

-- stripe_customers: the Stripe customer of a user, moved out of the monolith's users.stripe_customer_id.
-- A row exists only once the user has a Stripe customer. user_id is a user service id, with no foreign key.
create table stripe_customers
(
    user_id            uuid primary key,
    stripe_customer_id varchar(255)             not null,
    created_at         timestamp with time zone not null default now(),
    updated_at         timestamp with time zone not null default now(),
    constraint stripe_customers_stripe_customer_id_not_empty check (length(stripe_customer_id) > 0)
);
create unique index uq_stripe_customers_stripe_customer_id on stripe_customers (stripe_customer_id);
create trigger trigger_stripe_customers_updated_at
    before update
    on stripe_customers
    for each row
execute function set_updated_at();

-- parking_sessions: per-booking payment attempts. Name kept for backwards compat with the repo layer.
-- user_id and parking_id have no foreign keys (see bookings).
create table parking_sessions
(
    id                       uuid primary key,
    user_id                  uuid                     not null,
    parking_id               uuid                     not null,
    status                   payment_status           not null default 'pending',
    stripe_payment_intent_id varchar(255),
    price_cents              integer                  not null check (price_cents >= 0),
    created_at               timestamp with time zone not null default now(),
    updated_at               timestamp with time zone not null default now(),
    booking_id               uuid references bookings (id) on delete set null
);
-- Lookups: GetByStripePaymentIntentID expects a single row; unique prevents split payments from corrupting state.
create unique index uq_parking_sessions_intent on parking_sessions (stripe_payment_intent_id)
    where stripe_payment_intent_id is not null;
create index idx_parking_sessions_user on parking_sessions (user_id, created_at desc);
create index idx_parking_sessions_parking on parking_sessions (parking_id, created_at desc);
create index idx_parking_sessions_status on parking_sessions (status);
create index idx_parking_sessions_booking on parking_sessions (booking_id, created_at desc)
    where booking_id is not null;
create trigger trigger_parking_sessions_updated_at
    before update
    on parking_sessions
    for each row
execute function set_updated_at();

-- Idempotency table for Stripe webhook handlers.
create table processed_stripe_events
(
    stripe_event_id varchar(255) primary key,
    event_type      varchar(255)             not null,
    processed_at    timestamp with time zone not null default now()
);
-- Supports GetByEventType listing ordered by processed_at desc.
create index idx_processed_stripe_events_type on processed_stripe_events (event_type, processed_at desc);
