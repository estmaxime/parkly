drop trigger if exists trigger_parking_sessions_updated_at on parking_sessions;
drop table if exists processed_stripe_events;
drop table if exists parking_sessions;
drop index if exists uq_users_stripe_customer_id;
alter table users
    drop column if exists stripe_customer_id;
drop type if exists payment_status;
