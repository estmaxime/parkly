create type payment_status as enum ('pending', 'paid', 'failed', 'refunded', 'cancelled');

alter table users
    add column stripe_customer_id varchar(255);
-- Partial unique: only enforce uniqueness for users that have a Stripe customer.
create unique index uq_users_stripe_customer_id on users (stripe_customer_id)
    where stripe_customer_id is not null;

-- parking_sessions: per-booking payment attempts. Name kept for backwards compat with the repo layer.
create table parking_sessions
(
    id                       uuid primary key,
    user_id                  uuid                     not null references users (id) on delete cascade,
    parking_id               uuid                     not null references parkings (id) on delete restrict,
    status                   payment_status           not null default 'pending',
    stripe_payment_intent_id varchar(255),
    price_cents              integer                  not null check (price_cents >= 0),
    created_at               timestamp with time zone not null default now(),
    updated_at               timestamp with time zone not null default now()
);
-- Lookups: GetByStripePaymentIntentID expects a single row; unique prevents split payments from corrupting state.
create unique index uq_parking_sessions_intent on parking_sessions (stripe_payment_intent_id)
    where stripe_payment_intent_id is not null;
create index idx_parking_sessions_user on parking_sessions (user_id, created_at desc);
create index idx_parking_sessions_parking on parking_sessions (parking_id, created_at desc);
create index idx_parking_sessions_status on parking_sessions (status);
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
