-- triggers & functions
drop trigger if exists trigger_parking_sessions_updated_at on parking_sessions;
drop trigger if exists trigger_stripe_customers_updated_at on stripe_customers;
drop trigger if exists trigger_reject_overlapping_bookings on bookings;
drop trigger if exists trigger_bookings_updated_at on bookings;

drop function if exists reject_overlapping_pending_bookings();
drop function if exists set_updated_at();

-- tables (CASCADE drops dependent indices, constraints, and FKs)
drop table if exists outbox cascade;
drop table if exists processed_stripe_events cascade;
drop table if exists parking_sessions cascade;
drop table if exists stripe_customers cascade;
drop table if exists bookings cascade;

-- enums
drop type if exists booking_call_off_reason;
drop type if exists payment_status;
drop type if exists booking_status;
