drop index if exists idx_parking_sessions_booking;

alter table parking_sessions
    drop column if exists booking_id;
