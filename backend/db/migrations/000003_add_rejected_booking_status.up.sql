alter type booking_status add value 'rejected';

-- Recreate partial index and exclusion constraint to also exclude rejected bookings.
-- Rejected bookings, like cancelled ones, should not block the parking slot.
drop index if exists index_bookings_parking;

alter table bookings
    drop constraint if exists booking_no_overlap;

alter table bookings
    add constraint booking_no_overlap exclude using gist (
        parking_id with =,
        tstzrange(start_time, end_time, '[)') with &&
    ) where (deleted_at is null and status != 'cancelled' and status != 'rejected');

create index index_bookings_parking on bookings (parking_id, start_time, end_time)
    where deleted_at is null and status != 'cancelled' and status != 'rejected';
