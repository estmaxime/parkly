package events_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/outbox"
	"github.com/estmaxime/parkly/services/shared/outbox/outboxtest"

	chattingv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/chatting/v1"

	"github.com/estmaxime/parkly/services/chatting/internal/domain/aggregate"
	"github.com/estmaxime/parkly/services/chatting/internal/domain/entity"
	"github.com/estmaxime/parkly/services/chatting/internal/events"
)

func TestPublisher_MessageSent(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct{ content, preview string }{
		"short":          {"Привіт", "Привіт"},
		"exactly at 180": {strings.Repeat("я", 180), strings.Repeat("я", 180)},
		"cut at 180":     {strings.Repeat("я", 181), strings.Repeat("я", 177) + "..."},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			recipientID := uuid.New()
			msg := &aggregate.Message{
				ID: entity.NewMessageID(), ConversationID: entity.NewConversationID(), SenderID: entity.UserID(uuid.New()),
				ClientMessageID: nil, Content: tc.content, Status: entity.MessageStatusSent,
				SentAt: time.Date(2026, 12, 22, 10, 30, 0, 0, time.UTC), IsEdited: false, EditedAt: nil,
			}

			key, event := outboxtest.Saved[*chattingv1.ChatEvent](t, func(ctx context.Context, store *outbox.Store) error {
				return events.NewPublisher(store).MessageSent(ctx, msg, recipientID)
			})

			if key != msg.ConversationID.UUID().String() {
				t.Errorf("key = %q, want the conversation's id", key)
			}

			got := event.GetMessageSent()
			if got.GetPreview() != tc.preview {
				t.Errorf("preview = %q, want %q", got.GetPreview(), tc.preview)
			}

			if got.GetMessageId() != msg.ID.UUID().String() || got.GetConversationId() != key ||
				got.GetSenderId() != msg.SenderID.UUID().String() || got.GetRecipientId() != recipientID.String() ||
				!got.GetSentAt().AsTime().Equal(msg.SentAt) {
				t.Errorf("event = %v, want the ids and time of %+v", event, msg)
			}
		})
	}
}
