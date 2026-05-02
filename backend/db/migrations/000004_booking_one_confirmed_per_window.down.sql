drop trigger if exists trigger_reject_overlapping_bookings on bookings;
drop function if exists reject_overlapping_pending_bookings();

drop index if exists index_bookings_parking;

alter table bookings
    drop constraint if exists booking_no_overlap;

-- Restore the constraint from migration 003: exclude all non-terminal bookings.
alter table bookings
    add constraint booking_no_overlap exclude using gist (
        parking_id with =,
        tstzrange(start_time, end_time, '[)') with &&
    ) where (deleted_at is null and status != 'cancelled' and status != 'rejected');

create index index_bookings_parking on bookings (parking_id, start_time, end_time)
    where deleted_at is null and status != 'cancelled' and status != 'rejected';
