// Package postgres stores conversations and messages in Postgres.
package postgres

// Columns of conversations and messages.
const (
	conversationTable    = "conversations"
	messageTable         = "messages"
	idColumn             = "id"
	createdAtColumn      = "created_at"
	updatedAtColumn      = "updated_at"
	deletedAtColumn      = "deleted_at"
	user1IDColumn        = "user1_id"
	user2IDColumn        = "user2_id"
	deletedAtUser1Column = "deleted_at_user1"
	deletedAtUser2Column = "deleted_at_user2"
	conversationIDColumn = "conversation_id"
	senderIDColumn       = "sender_id"
	clientMessageColumn  = "client_message_id"
	contentColumn        = "content"
	statusColumn         = "status"
	sentAtColumn         = "sent_at"
	isEditedColumn       = "is_edited"
	editedAtColumn       = "edited_at"
)

// conversationColumns are the columns dto.ConversationDTO scans, in order.
const conversationColumns = "id, user1_id, user2_id, created_at, updated_at, deleted_at_user1, deleted_at_user2"

// messageColumns are the columns dto.MessageDTO scans, in order.
const messageColumns = "id, conversation_id, sender_id, client_message_id, content, status, sent_at, is_edited, edited_at"

// inboxQuery returns one page of a user's inbox ($1 the user, $2 limit, $3
// offset): each conversation they haven't removed, its last message and the
// number of the other participant's messages they haven't read. The page is
// cut first, so the two lateral lookups run only for its rows; both use the
// messages indexes. The unread filter is written out literally so the planner
// can use the partial index_messages_unread.
const inboxQuery = `
WITH page AS (
    SELECT ` + conversationColumns + `
    FROM conversations
    WHERE (user1_id = $1 AND deleted_at_user1 IS NULL)
       OR (user2_id = $1 AND deleted_at_user2 IS NULL)
    ORDER BY updated_at DESC, id DESC
    LIMIT $2 OFFSET $3
)
SELECT c.id, c.user1_id, c.user2_id, c.created_at, c.updated_at, c.deleted_at_user1, c.deleted_at_user2,
       lm.id, lm.conversation_id, lm.sender_id, lm.client_message_id, lm.content, lm.status,
       lm.sent_at, lm.is_edited, lm.edited_at,
       coalesce(unread.count, 0)
FROM page c
LEFT JOIN LATERAL (
    SELECT ` + messageColumns + `
    FROM messages m
    WHERE m.conversation_id = c.id AND m.deleted_at IS NULL
    ORDER BY m.sent_at DESC, m.id DESC
    LIMIT 1
) lm ON true
LEFT JOIN LATERAL (
    SELECT count(*) AS count
    FROM messages m
    WHERE m.conversation_id = c.id AND m.sender_id <> $1
      AND m.status <> 'read' AND m.deleted_at IS NULL
) unread ON true
ORDER BY c.updated_at DESC, c.id DESC`

// partnersQuery returns the other participant of every conversation $1 hasn't removed.
const partnersQuery = `
SELECT CASE WHEN user1_id = $1 THEN user2_id ELSE user1_id END
FROM conversations
WHERE (user1_id = $1 AND deleted_at_user1 IS NULL)
   OR (user2_id = $1 AND deleted_at_user2 IS NULL)`

// removeForUser1 and removeForUser2 set the removal time of the user (first
// argument) to now (second), keeping an earlier one, and leave the other
// participant's untouched.
const (
	removeForUser1 = "CASE WHEN user1_id = ? THEN COALESCE(deleted_at_user1, ?) ELSE deleted_at_user1 END"
	removeForUser2 = "CASE WHEN user2_id = ? THEN COALESCE(deleted_at_user2, ?) ELSE deleted_at_user2 END"
)

// getOrCreateSuffix makes the insert of a pair's conversation return the
// existing row instead, brought back into both inboxes. xmax is 0 only on a
// row this statement inserted, which tells a new conversation from an old one;
// DO UPDATE (unlike DO NOTHING) locks and returns the existing row, so two
// concurrent starts for the same pair both get it.
const getOrCreateSuffix = `
ON CONFLICT (user1_id, user2_id) DO UPDATE SET deleted_at_user1 = NULL, deleted_at_user2 = NULL
RETURNING ` + conversationColumns + `, (xmax = 0)`
