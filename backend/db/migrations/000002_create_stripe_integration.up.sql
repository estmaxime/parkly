create type payment_status as enum ('pending', 'paid', 'failed', 'refunded', 'cancelled');

alter table users
    add column stripe_customer_id varchar(255) unique;

create table parking_sessions
(
    id                       UUID primary key,
    user_id                  UUID references users (id),
    parking_id               UUID,
    status                   payment_status default 'pending',
    stripe_payment_intent_id varchar(255),
    price_cents              int not null,
    created_at               timestamp with time zone default now()
);

create table processed_stripe_events
(
    stripe_event_id varchar(255) primary key,
    event_type      VARCHAR(255) not null ,
    processed_at    timestamp with time zone default now()
);