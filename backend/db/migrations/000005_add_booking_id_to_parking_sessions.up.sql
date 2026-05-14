alter table parking_sessions
    add column booking_id uuid references bookings (id) on delete set null;

create index idx_parking_sessions_booking on parking_sessions (booking_id, created_at desc)
    where booking_id is not null;
