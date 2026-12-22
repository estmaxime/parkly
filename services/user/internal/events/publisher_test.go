package events_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/outbox"
	"github.com/estmaxime/parkly/services/shared/outbox/outboxtest"

	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"

	"github.com/estmaxime/parkly/services/user/internal/events"
	"github.com/estmaxime/parkly/services/user/internal/service/dto"
)

func TestPublisher_UserDeleted(t *testing.T) {
	t.Parallel()

	deleted := dto.UserDeleted{UserID: uuid.New(), Email: "olena@example.com", Firstname: "Olena", ByAdmin: true}

	key, event := outboxtest.Saved[*userv1.UserEvent](t, func(ctx context.Context, store *outbox.Store) error {
		return events.NewPublisher(store).UserDeleted(ctx, deleted)
	})

	if key != deleted.UserID.String() {
		t.Errorf("key = %q, want the user's id", key)
	}

	got := event.GetUserDeleted()
	if got.GetUserId() != deleted.UserID.String() || got.GetEmail() != deleted.Email ||
		got.GetFirstName() != deleted.Firstname || !got.GetByAdmin() {
		t.Errorf("event = %v, want %+v", event, deleted)
	}
}
