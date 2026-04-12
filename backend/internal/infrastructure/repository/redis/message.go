package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	pkgredis "github.com/PureTeamLead/parkly/pkg/cache/redis"
	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
)

// Key layout:
//   msg:{id}                         → JSON Message           TTL = msgTTL
//   conv:messages:{convID}           → ZSET score=sentAtMs    TTL = msgTTL
//                                        member=messageID
//   conv:unread:{convID}:{readerID}  → integer counter        TTL = msgTTL
//
// The ZSET stores only message IDs (not full blobs) as members.
// Individual message data lives in msg:{id} keys so edits only touch one key.
const (
	msgKeyPrefix        = "msg:"
	convMessagesPrefix  = "conv:messages:"
	convUnreadPrefix    = "conv:unread:"

	// maxCachedMessagesPerConv is the maximum number of message IDs kept
	// in the per-conversation sorted set. Oldest entries are trimmed on write.
	maxCachedMessagesPerConv = 200
)

type MessageRepository struct {
	rds    *pkgredis.RedisClient
	msgTTL time.Duration
}

func NewMessageRepository(rds *pkgredis.RedisClient, msgTTL time.Duration) *MessageRepository {
	return &MessageRepository{rds: rds, msgTTL: msgTTL}
}

// AddMessage stores the message JSON and inserts its ID into the per-conversation
// sorted set scored by sent_at milliseconds.
// After insertion the set is trimmed to maxCachedMessagesPerConv entries (oldest removed).
func (r *MessageRepository) AddMessage(ctx context.Context, msg *aggregate.Message) error {
	const op = "redis.(MessageRepository).AddMessage"

	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("%s: marshal: %w", op, err)
	}

	msgID := msg.ID.UUID().String()
	convID := msg.ConversationID.UUID().String()
	score := float64(msg.SentAt.UnixMilli())
	zsetKey := convMessagesKey(convID)

	pipe := r.rds.Pipeline()
	pipe.Set(ctx, msgKey(msgID), data, r.msgTTL)
	pipe.ZAdd(ctx, zsetKey, goredis.Z{Score: score, Member: msgID})
	// Keep only the most recent maxCachedMessagesPerConv entries.
	// ZREMRANGEBYRANK 0 -(N+1) removes everything below the Nth from the top.
	pipe.ZRemRangeByRank(ctx, zsetKey, 0, -(maxCachedMessagesPerConv+1))
	pipe.Expire(ctx, zsetKey, r.msgTTL)

	if _, err = pipe.Exec(ctx); err != nil {
		return fmt.Errorf("%s: pipeline exec: %w", op, err)
	}
	return nil
}

// GetMessage returns a single cached message. Returns pkgredis.ErrNotFound on miss.
func (r *MessageRepository) GetMessage(ctx context.Context, id uuid.UUID) (*aggregate.Message, error) {
	const op = "redis.(MessageRepository).GetMessage"
	var msg aggregate.Message
	if err := r.rds.GetJSON(ctx, msgKey(id.String()), &msg); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return &msg, nil
}

// GetMessages returns up to limit messages for a conversation starting at offset,
// in newest-first order. Returns pkgredis.ErrNotFound when the sorted set is not
// cached (cold cache), so the caller can fall back to Postgres.
//
// An empty slice (no error) means the offset is beyond the cached window.
func (r *MessageRepository) GetMessages(ctx context.Context, convID uuid.UUID, limit, offset uint64) ([]*aggregate.Message, error) {
	const op = "redis.(MessageRepository).GetMessages"

	zsetKey := convMessagesKey(convID.String())

	// Use a pipeline to check existence and fetch the ID range in one round trip.
	pipe := r.rds.Pipeline()
	existsCmd := pipe.Exists(ctx, zsetKey)
	start := int64(offset)
	stop := int64(offset+limit) - 1
	rangeCmd := pipe.ZRevRange(ctx, zsetKey, start, stop)

	if _, err := pipe.Exec(ctx); err != nil && !errors.Is(err, goredis.Nil) {
		return nil, fmt.Errorf("%s: pipeline exec: %w", op, err)
	}

	if existsCmd.Val() == 0 {
		// Key absent → cold cache, signal the service to hit Postgres.
		return nil, fmt.Errorf("%s: %w", op, pkgredis.ErrNotFound)
	}

	ids := rangeCmd.Val()
	if len(ids) == 0 {
		return []*aggregate.Message{}, nil
	}

	// Batch-fetch all msg:{id} keys in a single pipeline to avoid N round trips.
	return r.fetchMessagesByIDs(ctx, op, ids)
}

// UpdateMessage overwrites the msg:{id} JSON entry after an edit or status change.
// The sorted-set index is untouched because the score (sent_at) and member (ID) are stable.
func (r *MessageRepository) UpdateMessage(ctx context.Context, msg *aggregate.Message) error {
	const op = "redis.(MessageRepository).UpdateMessage"
	if err := r.rds.SetJSON(ctx, msgKey(msg.ID.UUID().String()), msg, r.msgTTL); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// RemoveMessage deletes a message's data key and removes it from the conversation's
// sorted set (soft-deleted messages should not appear in cached history).
func (r *MessageRepository) RemoveMessage(ctx context.Context, msgID, convID uuid.UUID) error {
	const op = "redis.(MessageRepository).RemoveMessage"

	pipe := r.rds.Pipeline()
	pipe.ZRem(ctx, convMessagesKey(convID.String()), msgID.String())
	pipe.Del(ctx, msgKey(msgID.String()))

	if _, err := pipe.Exec(ctx); err != nil && !errors.Is(err, goredis.Nil) {
		return fmt.Errorf("%s: pipeline exec: %w", op, err)
	}
	return nil
}

// InvalidateConversationMessages drops the entire per-conversation sorted set.
// Use this after bulk status changes (e.g. MarkReadByConversation) where all
// cached message objects are stale.
func (r *MessageRepository) InvalidateConversationMessages(ctx context.Context, convID uuid.UUID) error {
	const op = "redis.(MessageRepository).InvalidateConversationMessages"
	if err := r.rds.Delete(ctx, convMessagesKey(convID.String())); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// IncrUnread atomically increments the unread-message counter for readerID in convID.
// The TTL is set on first increment so the key self-expires even if never reset.
func (r *MessageRepository) IncrUnread(ctx context.Context, convID, readerID uuid.UUID) error {
	const op = "redis.(MessageRepository).IncrUnread"

	key := unreadKey(convID.String(), readerID.String())
	val, err := r.rds.Incr(ctx, key)
	if err != nil {
		return fmt.Errorf("%s: incr: %w", op, err)
	}
	// Set TTL only on the first increment to avoid resetting it on every message.
	if val == 1 {
		if err = r.rds.Expire(ctx, key, r.msgTTL); err != nil {
			return fmt.Errorf("%s: expire: %w", op, err)
		}
	}
	return nil
}

// ResetUnread sets the unread counter to 0 after the reader opens the conversation.
func (r *MessageRepository) ResetUnread(ctx context.Context, convID, readerID uuid.UUID) error {
	const op = "redis.(MessageRepository).ResetUnread"
	key := unreadKey(convID.String(), readerID.String())
	if err := r.rds.Set(ctx, key, 0, r.msgTTL); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// GetUnreadCount returns the cached unread count. Returns 0 (not an error) on cache miss.
func (r *MessageRepository) GetUnreadCount(ctx context.Context, convID, readerID uuid.UUID) (int64, error) {
	const op = "redis.(MessageRepository).GetUnreadCount"
	count, err := r.rds.GetInt(ctx, unreadKey(convID.String(), readerID.String()))
	if err != nil {
		if errors.Is(err, pkgredis.ErrNotFound) {
			return 0, nil
		}
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	return count, nil
}

// fetchMessagesByIDs fetches multiple msg:{id} entries via a single pipeline
// and deserializes them in order.
func (r *MessageRepository) fetchMessagesByIDs(ctx context.Context, op string, ids []string) ([]*aggregate.Message, error) {
	pipe := r.rds.Pipeline()
	cmds := make([]*goredis.StringCmd, len(ids))
	for i, id := range ids {
		cmds[i] = pipe.Get(ctx, msgKey(id))
	}

	if _, err := pipe.Exec(ctx); err != nil && !errors.Is(err, goredis.Nil) {
		return nil, fmt.Errorf("%s: batch get exec: %w", op, err)
	}

	out := make([]*aggregate.Message, 0, len(ids))
	for _, cmd := range cmds {
		raw, err := cmd.Bytes()
		if err != nil {
			// Individual message evicted before the ZSET entry expired — skip.
			continue
		}
		var msg aggregate.Message
		if err = json.Unmarshal(raw, &msg); err != nil {
			return nil, fmt.Errorf("%s: unmarshal: %w", op, err)
		}
		out = append(out, &msg)
	}
	return out, nil
}

func msgKey(id string) string              { return msgKeyPrefix + id }
func convMessagesKey(convID string) string { return convMessagesPrefix + convID }
func unreadKey(convID, readerID string) string {
	return convUnreadPrefix + convID + ":" + readerID
}
