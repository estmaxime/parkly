-- triggers & functions
drop trigger if exists trigger_cleanup_conversations on conversations;

drop function if exists delete_conversation_if_both_deleted();

-- tables (CASCADE drops dependent indices, constraints, and FKs)
drop table if exists outbox cascade;
drop table if exists messages cascade;
drop table if exists conversations cascade;

-- enums
drop type if exists message_status;
