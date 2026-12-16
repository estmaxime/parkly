-- triggers & functions
drop trigger if exists trigger_reject_overlapping_bookings on bookings;
drop trigger if exists trigger_cleanup_conversations on conversations;
drop trigger if exists trigger_bookings_updated_at on bookings;
drop trigger if exists trigger_reviews_updated_at on reviews;
drop trigger if exists trigger_parkings_updated_at on parkings;
drop trigger if exists trigger_users_updated_at on users;

drop function if exists reject_overlapping_pending_bookings();
drop function if exists delete_conversation_if_both_deleted();
drop function if exists set_updated_at();

-- tables (CASCADE drops dependent indices, constraints, and FKs)
drop table if exists oauth_providers cascade;
drop table if exists sessions cascade;
drop table if exists bookings cascade;
drop table if exists reviews cascade;
drop table if exists parking_photos cascade;
drop table if exists parkings cascade;
drop table if exists messages cascade;
drop table if exists conversations cascade;
drop table if exists users cascade;
drop table if exists photos cascade;

-- enums
drop type if exists booking_status;
drop type if exists vehicle_size;
drop type if exists spot_type;
drop type if exists message_status;
drop type if exists user_role;
