package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/PureTeamLead/parkly/internal/domain/aggregate"
	pkgredis "github.com/PureTeamLead/parkly/pkg/cache/redis"
	"github.com/google/uuid"
)

// Key layout:
//   conv:{id}          → JSON Conversation      TTL = convTTL
//   conv:inbox:{uid}   → JSON []*Conversation   TTL = convTTL
const (
	convKeyPrefix   = "conv:"
	convInboxPrefix = "conv:inbox:"
)

type ConversationRepository struct {
	rds *pkgredis.RedisClient
	ttl time.Duration
}

func NewConversationRepository(rds *pkgredis.RedisClient, ttl time.Duration) *ConversationRepository {
	return &ConversationRepository{rds: rds, ttl: ttl}
}

// SetConversation stores a conversation JSON blob.
func (r *ConversationRepository) SetConversation(ctx context.Context, conv *aggregate.Conversation) error {
	const op = "redis.(ConversationRepository).SetConversation"
	if err := r.rds.SetJSON(ctx, convKey(conv.ID.UUID()), conv, r.ttl); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// GetConversation retrieves a cached conversation. Returns pkgredis.ErrNotFound on cache miss.
func (r *ConversationRepository) GetConversation(ctx context.Context, id uuid.UUID) (*aggregate.Conversation, error) {
	const op = "redis.(ConversationRepository).GetConversation"
	var conv aggregate.Conversation
	if err := r.rds.GetJSON(ctx, convKey(id), &conv); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return &conv, nil
}

// SetInbox stores the paginated conversation list for a user.
func (r *ConversationRepository) SetInbox(ctx context.Context, userID uuid.UUID, convs []*aggregate.Conversation) error {
	const op = "redis.(ConversationRepository).SetInbox"
	if err := r.rds.SetJSON(ctx, inboxKey(userID), convs, r.ttl); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// GetInbox retrieves the cached conversation list for a user. Returns pkgredis.ErrNotFound on miss.
func (r *ConversationRepository) GetInbox(ctx context.Context, userID uuid.UUID) ([]*aggregate.Conversation, error) {
	const op = "redis.(ConversationRepository).GetInbox"
	var convs []*aggregate.Conversation
	if err := r.rds.GetJSON(ctx, inboxKey(userID), &convs); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return convs, nil
}

// InvalidateConversation evicts the conversation entry and both participants' inboxes in one DEL call.
func (r *ConversationRepository) InvalidateConversation(ctx context.Context, convID, user1ID, user2ID uuid.UUID) error {
	const op = "redis.(ConversationRepository).InvalidateConversation"
	if err := r.rds.Delete(ctx, convKey(convID), inboxKey(user1ID), inboxKey(user2ID)); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// InvalidateInbox evicts a single user's inbox, e.g. after a new conversation is created.
func (r *ConversationRepository) InvalidateInbox(ctx context.Context, userID uuid.UUID) error {
	const op = "redis.(ConversationRepository).InvalidateInbox"
	if err := r.rds.Delete(ctx, inboxKey(userID)); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func convKey(id uuid.UUID) string   { return convKeyPrefix + id.String() }
func inboxKey(id uuid.UUID) string  { return convInboxPrefix + id.String() }
