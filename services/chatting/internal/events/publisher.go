// Package events turns what happened in this service into the messages of
// services/protos and saves them in the outbox, which sends them to Kafka.
package events

import (
	"context"
	"unicode/utf8"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/estmaxime/parkly/services/shared/outbox"

	chattingv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/chatting/v1"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/chatting/internal/service"
)

// maxPreview is how many characters of a message leave this service: what a push shows.
const (
	maxPreview = 180
	ellipsis   = "..."
)

// Publisher saves the chatting service's events.
type Publisher struct {
	outbox *outbox.Store
}

var _ service.EventPublisher = (*Publisher)(nil)

// NewPublisher returns a Publisher that saves events in store.
func NewPublisher(store *outbox.Store) *Publisher {
	return &Publisher{outbox: store}
}

// MessageSent makes the notification service send the recipient a push.
func (p *Publisher) MessageSent(ctx context.Context, msg *aggregate.Message, recipientID uuid.UUID) error {
	conversationID := msg.ConversationID.UUID().String()

	return p.outbox.Add(ctx, conversationID, &chattingv1.ChatEvent{
		Event: &chattingv1.ChatEvent_MessageSent{
			MessageSent: &chattingv1.MessageSent{
				MessageId:      msg.ID.UUID().String(),
				ConversationId: conversationID,
				SenderId:       msg.SenderID.UUID().String(),
				RecipientId:    recipientID.String(),
				Preview:        preview(msg.Content),
				SentAt:         timestamppb.New(msg.SentAt),
			},
		},
	})
}

// preview cuts content to maxPreview characters, the last ones being dots when it was longer.
func preview(content string) string {
	if utf8.RuneCountInString(content) <= maxPreview {
		return content
	}

	return string([]rune(content)[:maxPreview-len(ellipsis)]) + ellipsis
}
