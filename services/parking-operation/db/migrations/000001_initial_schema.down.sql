-- triggers & functions
drop trigger if exists trigger_reviews_updated_at on reviews;
drop trigger if exists trigger_parkings_updated_at on parkings;

drop function if exists set_updated_at();

-- tables (CASCADE drops dependent indices, constraints, and FKs)
drop table if exists outbox cascade;
drop table if exists parking_booking_counts cascade;
drop table if exists reviews cascade;
drop table if exists parking_photos cascade;
drop table if exists parkings cascade;
drop table if exists photos cascade;

-- enums
drop type if exists vehicle_size;
drop type if exists spot_type;
