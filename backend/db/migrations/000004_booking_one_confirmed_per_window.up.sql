-- Allow multiple pending bookings for the same parking/time window.
-- Only a confirmed (active) booking exclusively holds a slot.

drop index if exists index_bookings_parking;

alter table bookings
    drop constraint if exists booking_no_overlap;

-- Only one active booking may occupy any parking time window.
alter table bookings
    add constraint booking_no_overlap exclude using gist (
        parking_id with =,
        tstzrange(start_time, end_time, '[)') with &&
    ) where (deleted_at is null and status = 'active');

create index index_bookings_parking on bookings (parking_id, start_time, end_time)
    where deleted_at is null and status = 'active';

-- When a booking is confirmed (pending -> active), automatically reject every
-- other pending booking for the same parking whose time window overlaps.
create or replace function reject_overlapping_pending_bookings()
returns trigger as $$
begin
    if new.status = 'active' and old.status = 'pending' then
        update bookings
           set status     = 'rejected',
               updated_at = now()
         where parking_id  = new.parking_id
           and id          != new.id
           and status      = 'pending'
           and deleted_at  is null
           and tstzrange(start_time, end_time, '[)') && tstzrange(new.start_time, new.end_time, '[)');
    end if;
    return new;
end;
$$ language plpgsql;

create trigger trigger_reject_overlapping_bookings
    after update on bookings
    for each row
    execute function reject_overlapping_pending_bookings();
