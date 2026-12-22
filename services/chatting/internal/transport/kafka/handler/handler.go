// Package handler handles the events the chatting service gets from the other
// services, on top of the service layer.
package handler

import (
	"context"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/kafka"

	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"
)

// ConversationService removes what this service holds of a user.
type ConversationService interface {
	DeleteAllOfUser(ctx context.Context, userID uuid.UUID) error
}

// Handler handles the events of the topics in Subscriptions.
type Handler struct {
	conversations ConversationService
}

// New returns a Handler.
func New(conversations ConversationService) *Handler {
	return &Handler{conversations: conversations}
}

// Subscriptions are the topics this service reads.
func (h *Handler) Subscriptions() []kafka.Subscription {
	return []kafka.Subscription{kafka.On(h.UserEvent)}
}

// UserEvent handles parkly.users: a deleted user's conversations are deleted.
func (h *Handler) UserEvent(ctx context.Context, _ kafka.Meta, event *userv1.UserEvent) error {
	deleted := event.GetUserDeleted()
	if deleted == nil {
		return kafka.SkipUnknown(ctx)
	}

	userID, err := kafka.ParseID("user_id", deleted.GetUserId())
	if err != nil {
		return err
	}

	return h.conversations.DeleteAllOfUser(ctx, userID) //nolint:wrapcheck // the consumer logs service errors as they are
}
