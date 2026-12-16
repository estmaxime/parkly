-- Restore the original index and exclusion constraint (excluding only 'cancelled').
drop index if exists index_bookings_parking;

alter table bookings
    drop constraint if exists booking_no_overlap;

alter table bookings
    add constraint booking_no_overlap exclude using gist (
        parking_id with =,
        tstzrange(start_time, end_time, '[)') with &&
    ) where (deleted_at is null and status != 'cancelled');

create index if not exists index_bookings_parking on bookings (parking_id, start_time, end_time)
    where deleted_at is null and status != 'cancelled';

-- PostgreSQL does not support removing enum values; a full enum recreation is required.
-- To fully revert, manually recreate the booking_status type without 'rejected':
--   1. Add a temporary column with the old type
--   2. Migrate data (rejected -> cancelled)
--   3. Drop the original column and type
--   4. Recreate the type and column
-- This is intentionally left as a manual step to avoid data loss.
