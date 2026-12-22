-- extensions
-- btree_gist enables UUID equality inside EXCLUDE USING gist constraints (bookings overlap prevention).
create extension if not exists "btree_gist";

-- UUID ids are v7 and made by the service. They have no default, so an insert that forgets one fails.

-- enums
create type booking_status as enum ('pending', 'active', 'completed', 'cancelled', 'rejected');
create type payment_status as enum ('pending', 'paid', 'failed', 'refunded', 'cancelled');
create type booking_call_off_reason as enum
    ('driver', 'owner', 'admin', 'slot_taken', 'listing_deleted', 'account_deleted');

-- trigger for updated_at
create or replace function set_updated_at() returns trigger as
$$
begin
    new.updated_at = now();
    return new;
end;
$$ language plpgsql;

-- bookings
-- parking_id is a parking-operation id, user_id (the driver) and owner_id (the listing's owner) are user service
-- ids, with no foreign keys: the listing is read over gRPC when the booking is created, and the "listing deleted"
-- and "user deleted" events replace the monolith's on delete restrict / cascade.
create table bookings
(
    id                     uuid primary key,
    parking_id             uuid                     not null,
    user_id                uuid                     not null,
    owner_id               uuid                     not null,
    status                 booking_status           not null default 'pending',
    start_time             timestamp with time zone not null,
    end_time               timestamp with time zone not null,
    gate_code              varchar(10),
    parking_instructions   text,
    -- The price, set by the service from the listing's rates: an amount in the currency's smallest unit.
    amount_cents           bigint                   not null check (amount_cents >= 0),
    currency               char(3)                  not null check (currency ~ '^[A-Z]{3}$'),
    -- The listing as it was when it was booked, copied from parking-operation, so the booking keeps it.
    parking_title          varchar(255)             not null,
    parking_address        text                     not null,
    latitude               double precision         not null check (latitude between -90 and 90),
    longitude              double precision         not null check (longitude between -180 and 180),
    -- Why the booking was cancelled or rejected.
    called_off_reason      booking_call_off_reason,
    -- The booking was called off, but its event isn't published yet: that waits for the refund. RefundJob
    -- finishes the ones that are left.
    call_off_event_pending boolean                  not null default false,
    -- When the driver was asked for a review, so it happens once.
    review_reminded_at     timestamp with time zone,
    created_at             timestamp with time zone not null default now(),
    updated_at             timestamp with time zone not null default now(),
    deleted_at             timestamp with time zone,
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
-- The lists are ordered by start time, newest first: GET /v1/bookings/mine and GET /v1/bookings?parking_id=.
create index index_bookings_user on bookings (user_id, start_time desc)
    where deleted_at is null;
create index index_bookings_parking_start on bookings (parking_id, start_time desc)
    where deleted_at is null;
-- The open bookings on the listings of an account that was deleted.
create index index_bookings_owner_open on bookings (owner_id)
    where deleted_at is null and status in ('pending', 'active');
-- The ended bookings whose driver wasn't asked for a review yet, looked up every minute.
create index index_bookings_review_due on bookings (end_time)
    where deleted_at is null and status = 'active' and review_reminded_at is null;
create trigger trigger_bookings_updated_at
    before update
    on bookings
    for each row
execute function set_updated_at();

-- When a booking is confirmed (pending -> active), automatically reject every
-- other pending booking for the same parking whose time window overlaps. The
-- service refunds them and publishes their events (call_off_event_pending).
create or replace function reject_overlapping_pending_bookings()
returns trigger as $$
begin
    update bookings
       set status = 'rejected',
           called_off_reason = 'slot_taken',
           call_off_event_pending = true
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
    currency                 char(3)                  not null check (currency ~ '^[A-Z]{3}$'),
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
