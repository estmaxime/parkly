-- UUID ids are v7 and made by the service. They have no default, so an insert that forgets one fails.

-- enums
create type message_status as enum ('sent', 'delivered', 'read');

-- conversations
-- user1_id and user2_id are user service ids, with no foreign keys: the recipient is checked over gRPC
-- when the conversation is created, and a "user deleted" event replaces the monolith's on delete cascade.
create table conversations
(
    id               uuid primary key,
    user1_id         uuid                     not null,
    user2_id         uuid                     not null,
    created_at       timestamp with time zone not null default now(),
    updated_at       timestamp with time zone not null default now(),
    deleted_at_user1 timestamp with time zone,
    deleted_at_user2 timestamp with time zone,
    constraint conversation_users_ordered check (user1_id < user2_id),
    constraint conversation_unique unique (user1_id, user2_id)
);
create index index_conversations_user1 on conversations (user1_id)
    where deleted_at_user1 is null;
create index index_conversations_user2 on conversations (user2_id)
    where deleted_at_user2 is null;
-- Supports the inbox, ordered by updated_at desc.
create index index_conversations_updated_at on conversations (updated_at desc);

-- messages
-- sender_id is a user service id, with no foreign key (see conversations).
create table messages
(
    id              uuid primary key,
    conversation_id uuid                     not null references conversations (id) on delete cascade,
    sender_id       uuid                     not null,
    content         text                     not null,
    status          message_status           not null default 'sent',
    sent_at         timestamp with time zone not null default now(),
    is_edited       boolean                  not null default false,
    edited_at       timestamp with time zone,
    deleted_at      timestamp with time zone,
    -- The sender's own id for the message, so a resend returns the stored message instead of a copy.
    client_message_id text,
    constraint message_content_not_empty check (length(content) > 0),
    constraint message_client_message_id_length check (length(client_message_id) between 1 and 128),
    constraint message_edited_timestamp check (
        (is_edited = false and edited_at is null) or
        (is_edited = true and edited_at is not null)
        )
);
-- Not partial on deleted_at: deleting a conversation cascades here with "where conversation_id = $1",
-- which can't use an index limited to deleted_at is null and would read the whole table. Queries that
-- filter on deleted_at is null still use this index; deleted rows are skipped when the row is read.
-- id breaks ties between messages sent in the same microsecond, for the (sent_at, id) keyset paging.
create index index_messages_conversation_sent on messages (conversation_id, sent_at desc, id desc);
-- The inbox counts each conversation's unread messages; this keeps that to the unread rows.
create index index_messages_unread on messages (conversation_id, sender_id)
    where status <> 'read' and deleted_at is null;
-- One client_message_id per sender. Rows without one (null) never conflict.
create unique index index_messages_sender_client_message on messages (sender_id, client_message_id);

-- trigger for cleaning up conversations when both users have soft-deleted
create or replace function delete_conversation_if_both_deleted()
    returns trigger as
$$
begin
    if new.deleted_at_user1 is not null and new.deleted_at_user2 is not null then
        delete from conversations where id = new.id;
    end if;
    return new;
end;
$$ language plpgsql;

create trigger trigger_cleanup_conversations
    after update of deleted_at_user1, deleted_at_user2
    on conversations
    for each row
execute function delete_conversation_if_both_deleted();

-- outbox: events saved in the transaction of the change they are about, until shared/outbox has sent them to Kafka
-- traceparent is the trace the change was made in (W3C traceparent), so that sending and handling its event
-- show up in the same trace. Null for an event saved outside a trace.
create table outbox
(
    id          bigint generated always as identity primary key,
    event_id    uuid                     not null,
    topic       text                     not null,
    key         text                     not null,
    request_id  uuid,
    payload     bytea                    not null,
    created_at  timestamp with time zone not null default now(),
    traceparent text
);
